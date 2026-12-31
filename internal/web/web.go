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
	"github.com/agn1kobi/job-finder/internal/codehealth"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

const (
	longWait = 30
	newJobs  = 15
)

//go:embed web.html
var pageHTML string

var pageTemplate = template.Must(template.New("page").Parse(pageHTML))

type Server struct {
	log       *applog.Store
	companies *search.Store
	health    *health.Store
	jobs      *joblist.Store
	now       func() time.Time
	code      codehealth.Code
	measuring chan struct{}

	lock    sync.Mutex
	message string
}

func New(log *applog.Store, companies *search.Store, jobs *joblist.Store, runs *health.Store) *Server {
	return &Server{log: log, companies: companies, jobs: jobs, health: runs, now: time.Now,
		code: codehealth.Code{Dir: "."}, measuring: make(chan struct{}, 1)}
}

func (web *Server) Serve(port int) error {
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	fmt.Printf("Open http://%s in your browser. Press Ctrl+C to stop.\n", listener.Addr())
	server := &http.Server{Handler: web.Handler(), ReadHeaderTimeout: 10 * time.Second}
	return server.Serve(listener)
}

func (web *Server) Handler() http.Handler {
	// Other websites in your browser can send requests to this computer too. These two
	// checks stop them from changing or reading your log.
	return onlyLocal(http.NewCrossOriginProtection().Handler(web.routes()))
}

func (web *Server) routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", web.show)
	mux.HandleFunc("GET /health", web.showHealth)
	mux.HandleFunc("POST /health/mistakes", web.makeMistakes)
	mux.HandleFunc("GET /data", web.showData)
	mux.HandleFunc("GET /application", web.showHistory)
	mux.HandleFunc("GET "+proposalsPath, web.showProposals)
	mux.HandleFunc("POST "+proposalsPath, web.decide)
	mux.HandleFunc("POST /mark", web.mark)
	mux.HandleFunc("POST /flag", web.flag)
	mux.HandleFunc("POST /find", web.find)
	return mux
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

type item struct {
	Row     *applog.Application
	Group   applog.Group
	Days    int
	Long    bool
	Link    string
	Guessed string
	Actions []applog.Action
	Emails  int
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
	changes, _, err := web.proposals(r.Context())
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
		"Message": web.takeMessage(), "Back": pageLink(group, order), "LongWait": longWait, "Health": report, "Proposed": len(changes),
	})
	if err != nil {
		fmt.Fprintln(os.Stderr, "page:", err)
	}
}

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
	emails, err := web.log.CountEmails(ctx)
	if err != nil {
		return nil, err
	}
	items := itemsOf(log, guessed, web.now())
	for i := range items {
		items[i].Emails = emails[items[i].Row.ID]
	}
	return items, nil
}

var link = regexp.MustCompile(`https?://\S+`)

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

func sortItems(items []item, order string) {
	name, down := strings.CutPrefix(order, "-")
	slices.SortStableFunc(items, func(a, b item) int {
		x, y := sortText(a, name), sortText(b, name)
		if x == "" || y == "" {
			return cmp.Compare(y, x)
		}
		if down {
			x, y = y, x
		}
		return cmp.Compare(x, y)
	})
}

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
			return fmt.Sprintf("%06d", it.Days)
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
	jobs, err := web.jobs.Open(r.Context())
	if err != nil {
		web.finish(w, r, "", err)
		return
	}
	added, err := web.addJobs(r.Context(), vacancy.Fitting(jobs))
	web.finish(w, r, fmt.Sprintf("%d new jobs added under \"to apply\".", added), err)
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

func (web *Server) finish(w http.ResponseWriter, r *http.Request, message string, err error) {
	if err != nil {
		message = "Not done: " + err.Error()
	}
	web.lock.Lock()
	web.message = message
	web.lock.Unlock()
	back := "/"
	if _, query, found := strings.Cut(r.FormValue("back"), "?"); found {
		back = "/?" + query
	}
	if r.FormValue("back") == proposalsPath {
		back = proposalsPath
	}
	http.Redirect(w, r, back, http.StatusSeeOther) //nolint:gosec // back is always one of our own pages
}
