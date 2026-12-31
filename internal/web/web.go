// Package web shows your applications as a page in the browser.
package web

import (
	"cmp"
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

const (
	longWait = 30 // days without an answer before the page points it out
	newJobs  = 15 // how many jobs one click on "Find new jobs" adds
)

//go:embed web.html
var pageHTML string

var pageTemplate = template.Must(template.New("page").Parse(pageHTML))

// Server is the page with your applications. It reads the database again for
// every click, so it also shows what the other commands wrote.
type Server struct {
	client    *http.Client
	log       *applog.Store
	companies *search.Store
	health    *health.Store
	boards    []board.Board // the ones you chose yourself
	now       func() time.Time

	lock    sync.Mutex // guards message: clicks can overlap
	message string     // shown once, on the next page
}

// New returns the page. The boards are the ones you chose yourself.
func New(client *http.Client, log *applog.Store, companies *search.Store, runs *health.Store, boards []board.Board) *Server {
	return &Server{client: client, log: log, companies: companies, health: runs, boards: boards, now: time.Now}
}

// Serve is the web command. It runs until you stop it.
func (web *Server) Serve(port int) error {
	// 127.0.0.1 means that only this computer can open the page.
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	fmt.Printf("Open http://%s in your browser. Press Ctrl+C to stop.\n", listener.Addr())
	server := &http.Server{Handler: web.Handler(), ReadHeaderTimeout: 10 * time.Second}
	return server.Serve(listener)
}

// Handler connects each address to its function.
func (web *Server) Handler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", web.show)
	mux.HandleFunc("POST /mark", web.mark)
	mux.HandleFunc("POST /flag", web.flag)
	mux.HandleFunc("POST /find", web.find)
	// Other websites in your browser can send requests to this computer too.
	// These two checks stop them from changing or reading your log.
	return onlyLocal(http.NewCrossOriginProtection().Handler(mux))
}

func onlyLocal(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "127.0.0.1" && host != "localhost") {
			http.Error(w, "Open this page as localhost.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// item is one line of the table.
type item struct {
	Row     *applog.Application
	Group   applog.Group
	Days    int // -1 when unknown
	Long    bool
	Link    string
	Guessed string // the website, when only its name says it is this company
	Actions []applog.Action
}

type tab struct {
	Name, Link string
	Count      int
	Current    bool
}

type column struct{ Name, Link, Arrow string }

func (web *Server) show(w http.ResponseWriter, r *http.Request) {
	items, err := web.items(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	report, err := web.health.Report(r.Context(), web.now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	group := cmp.Or(r.FormValue("show"), "all")
	order := cmp.Or(r.FormValue("sort"), "-applied")
	shown := filterItems(items, group)
	sortItems(shown, order)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = pageTemplate.Execute(w, map[string]any{
		"Tabs": tabs(items, group, order), "Columns": columns(group, order), "Items": shown,
		"Message": web.takeMessage(), "Back": pageLink(group, order), "LongWait": longWait, "Health": report,
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "page:", err)
	}
}

// takeMessage returns the message and forgets it, so it shows only once.
func (web *Server) takeMessage() string {
	web.lock.Lock()
	defer web.lock.Unlock()
	message := web.message
	web.message = ""
	return message
}

func (web *Server) items(ctx context.Context) ([]item, error) {
	log, err := web.log.Load(ctx)
	if err != nil {
		return nil, err
	}
	guessed, err := web.companies.GuessedWebsites(ctx)
	if err != nil {
		return nil, err
	}
	return itemsOf(log, guessed, web.now()), nil
}

var link = regexp.MustCompile(`https?://\S+`)

// itemsOf makes the lines of the table. Guessed has websites by KvK number.
func itemsOf(log *applog.Log, guessed map[string]string, today time.Time) []item {
	var items []item
	for _, row := range log.Applications {
		days := applog.DaysWaiting(row, today)
		items = append(items, item{
			Row:     row,
			Group:   applog.GroupOf(row),
			Days:    days,
			Long:    days >= longWait,
			Link:    link.FindString(row.Note),
			Guessed: guessed[row.KvK],
			Actions: applog.ActionsFor(row),
		})
	}
	return items
}

// longWaits is the name of the tab for applications without an answer.
var longWaits = fmt.Sprintf("no answer in %d days", longWait)

func filterItems(items []item, group string) []item {
	var kept []item
	for _, it := range items {
		if group == "all" || group == string(it.Group) || group == longWaits && it.Long {
			kept = append(kept, it)
		}
	}
	return kept
}

// sortItems sorts by a column name. A minus in front turns the order around.
// Lines with nothing in that column always come last.
func sortItems(items []item, order string) {
	name, down := strings.CutPrefix(order, "-")
	slices.SortStableFunc(items, func(a, b item) int {
		x, y := sortText(a, name), sortText(b, name)
		if x == "" || y == "" {
			return cmp.Compare(y, x) // the empty one last
		}
		if down {
			x, y = y, x
		}
		return cmp.Compare(x, y)
	})
}

// sortText is what a column sorts on. Dates like 2026-12-30 sort as text.
func sortText(it item, name string) string {
	switch name {
	case "company":
		return strings.ToLower(it.Row.Company)
	case "role":
		return strings.ToLower(it.Row.Role)
	case "status":
		return string(it.Group) + " " + it.Row.Result
	case "applied":
		return it.Row.DateApplied
	case "days":
		if it.Days >= 0 {
			return fmt.Sprintf("%06d", it.Days) // zeros in front: 9 before 10
		}
	}
	return ""
}

func pageLink(group, order string) string {
	return "/?" + url.Values{"show": {group}, "sort": {order}}.Encode()
}

func tabs(items []item, current, order string) []tab {
	var tabs []tab
	for _, name := range []string{"all", string(applog.ToApply), string(applog.NoAnswer), longWaits, string(applog.InProgress), string(applog.Closed), string(applog.NotApplied)} {
		tabs = append(tabs, tab{name, pageLink(name, order), len(filterItems(items, name)), name == current})
	}
	return tabs
}

// columns makes the headings. A click on the current one turns it around.
func columns(group, order string) []column {
	var columns []column
	for _, name := range []string{"company", "role", "status", "applied", "days"} {
		next, arrow := name, ""
		switch order {
		case name:
			next, arrow = "-"+name, "▲"
		case "-" + name:
			arrow = "▼"
		}
		columns = append(columns, column{name, pageLink(group, next), arrow})
	}
	return columns
}

// idOf reads which application a form is about.
func idOf(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil {
		return 0, applog.ErrNotFound
	}
	return id, nil
}

func (web *Server) mark(w http.ResponseWriter, r *http.Request) {
	message, err := web.markRow(r)
	web.finish(w, r, message, err)
}

func (web *Server) markRow(r *http.Request) (message string, err error) {
	id, err := idOf(r)
	if err != nil {
		return "", err
	}
	err = web.log.Update(r.Context(), func(log *applog.Log) error {
		row, err := log.Find(id)
		if err != nil {
			return err
		}
		action := applog.Action(r.FormValue("action"))
		message = fmt.Sprintf("%s: %s is now marked %q.", row.Company, row.Role, action)
		return row.Mark(action, web.now())
	})
	return message, err
}

func (web *Server) flag(w http.ResponseWriter, r *http.Request) {
	web.finish(w, r, "Saved your note for Claude.", web.saveFlag(r))
}

// saveFlag adds to the list of things that Claude should fix.
func (web *Server) saveFlag(r *http.Request) error {
	note := strings.TrimSpace(r.FormValue("note"))
	if note == "" {
		return errors.New("write what is wrong first")
	}
	id, err := idOf(r)
	if err != nil {
		return err
	}
	return web.log.Flag(r.Context(), id, note)
}

func (web *Server) find(w http.ResponseWriter, r *http.Request) {
	found, err := web.companies.Boards(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	boards := slices.Concat(web.boards, found)
	var all []vacancy.Job
	var errs []error
	err = web.health.Record(r.Context(), health.Jobs, func() (health.Result, error) {
		all, errs = board.FetchAll(web.client, boards)
		return health.Result{Found: len(all), Failed: len(errs)}, nil
	})
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	for _, err := range errs {
		fmt.Fprintln(os.Stderr, "skipped", err)
	}
	added, err := web.addJobs(r.Context(), vacancy.Fitting(all))
	message := fmt.Sprintf("%d new jobs added under \"to apply\".", added)
	if len(errs) > 0 {
		message += fmt.Sprintf(" %d of %d boards could not be read: see the terminal.", len(errs), len(boards))
	}
	web.finish(w, r, message, err)
}

func (web *Server) addJobs(ctx context.Context, jobs []vacancy.Job) (added int, err error) {
	err = web.log.Update(ctx, func(log *applog.Log) error {
		picked := applog.PickMixed(jobs, log.Entries(), newJobs)
		log.AddShown(picked, web.now())
		added = len(picked)
		return nil
	})
	return added, err
}

// finish sends the browser back to the table, which shows the message. After
// a redirect, reloading the page does not press the button again.
func (web *Server) finish(w http.ResponseWriter, r *http.Request, message string, err error) {
	if err != nil {
		message = "Not done: " + err.Error()
	}
	web.lock.Lock()
	web.message = message
	web.lock.Unlock()
	back := "/"
	if _, query, found := strings.Cut(r.FormValue("back"), "?"); found {
		back = "/?" + query // only our own page, never another website
	}
	http.Redirect(w, r, back, http.StatusSeeOther) //nolint:gosec // back always starts with "/" or "/?"
}
