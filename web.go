package main

import (
	"cmp"
	_ "embed"
	"encoding/csv"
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
)

const (
	longWait = 30 // days without an answer before the page points it out
	newJobs  = 15 // how many jobs one click on "Find new jobs" adds
)

//go:embed web.html
var pageHTML string

var pageTemplate = template.Must(template.New("page").Parse(pageHTML))

// Web is the page with your applications. It reads the log again for every
// click, so it also shows what the other commands wrote.
type Web struct {
	client    *http.Client
	logPath   string
	flagsPath string
	foundPath string
	boards    []Board
	now       func() time.Time

	lock    sync.Mutex // guards the files and message: clicks can overlap
	message string     // shown once, on the next page
}

// serveWeb is the web command.
func serveWeb(client *http.Client, port int) error {
	boards, err := ReadBoards(boardsPath)
	if err != nil {
		return err
	}
	web := &Web{client: client, logPath: logPath, flagsPath: flagsPath, foundPath: foundPath, boards: boards, now: time.Now}
	// 127.0.0.1 means that only this computer can open the page.
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	fmt.Printf("Open http://%s in your browser. Press Ctrl+C to stop.\n", listener.Addr())
	return http.Serve(listener, web.Handler())
}

// Handler connects each address to its function.
func (web *Web) Handler() http.Handler {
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
	Index   int // position in the log
	Row     Row
	Group   Group
	Days    int // -1 when unknown
	Long    bool
	Link    string
	Guessed string // the website, when only its name says it is this company
	Actions []Action
}

type tab struct {
	Name, Link string
	Count      int
	Current    bool
}

type column struct{ Name, Link, Arrow string }

func (web *Web) show(w http.ResponseWriter, r *http.Request) {
	web.lock.Lock()
	defer web.lock.Unlock()
	log, err := OpenLog(web.logPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	group := cmp.Or(r.FormValue("show"), "all")
	order := cmp.Or(r.FormValue("sort"), "-applied")
	found, err := ReadFound(web.foundPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	items := itemsOf(log, found, web.now())
	shown := filterItems(items, group)
	sortItems(shown, order)

	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	err = pageTemplate.Execute(w, map[string]any{
		"Tabs": tabs(items, group, order), "Columns": columns(group, order), "Items": shown,
		"Message": web.message, "Back": pageLink(group, order), "LongWait": longWait,
	})
	web.message = ""
	if err != nil {
		fmt.Fprintln(os.Stderr, "page:", err)
	}
}

var link = regexp.MustCompile(`https?://\S+`)

func itemsOf(log *LogFile, found []Found, today time.Time) []item {
	guessed := map[string]string{} // by KvK number
	for _, f := range found {
		if f.Proof == "name" && f.Sponsor.KvK != "" {
			guessed[f.Sponsor.KvK] = f.Website
		}
	}
	var items []item
	for i, row := range log.Rows {
		days := DaysWaiting(row, today)
		items = append(items, item{i, row, GroupOf(row), days, days >= longWait, link.FindString(row["note"]), guessed[row["kvk"]], ActionsFor(row)})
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
	case "company", "role":
		return strings.ToLower(it.Row[name])
	case "status":
		return string(it.Group) + " " + it.Row["result"]
	case "applied":
		return it.Row["date_applied"]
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
	for _, name := range []string{"all", string(ToApply), string(NoAnswer), longWaits, string(InProgress), string(Closed), string(NotApplied)} {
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

// rowOf finds the row that a form is about. Many rows have no number, so the
// form sends the position, plus the company and role to be sure that the log
// did not change in between.
func rowOf(log *LogFile, r *http.Request) (Row, error) {
	index, err := strconv.Atoi(r.FormValue("index"))
	if err != nil || index < 0 || index >= len(log.Rows) ||
		log.Rows[index]["company"] != r.FormValue("company") || log.Rows[index]["role"] != r.FormValue("role") {
		return nil, errors.New("the log has changed, so nothing was saved: please try again")
	}
	return log.Rows[index], nil
}

func (web *Web) mark(w http.ResponseWriter, r *http.Request) {
	web.lock.Lock()
	defer web.lock.Unlock()
	message, err := web.markRow(r)
	web.finish(w, r, message, err)
}

func (web *Web) markRow(r *http.Request) (string, error) {
	log, err := OpenLog(web.logPath)
	if err != nil {
		return "", err
	}
	row, err := rowOf(log, r)
	if err != nil {
		return "", err
	}
	action := Action(r.FormValue("action"))
	if err := row.Mark(action, web.now()); err != nil {
		return "", err
	}
	return fmt.Sprintf("%s: %s is now marked %q.", row["company"], row["role"], action), log.Save(web.logPath)
}

func (web *Web) flag(w http.ResponseWriter, r *http.Request) {
	web.lock.Lock()
	defer web.lock.Unlock()
	web.finish(w, r, "Saved your note for Claude in "+web.flagsPath+".", web.saveFlag(r))
}

// saveFlag adds a line to the list of things that Claude should fix.
func (web *Web) saveFlag(r *http.Request) error {
	note := strings.TrimSpace(r.FormValue("note"))
	if note == "" {
		return errors.New("write what is wrong first")
	}
	log, err := OpenLog(web.logPath)
	if err != nil {
		return err
	}
	row, err := rowOf(log, r)
	if err != nil {
		return err
	}
	file, err := os.OpenFile(web.flagsPath, os.O_CREATE|os.O_APPEND|os.O_WRONLY, 0o600)
	if err != nil {
		return err
	}
	defer file.Close()
	info, err := file.Stat()
	if err != nil {
		return err
	}
	out := csv.NewWriter(file)
	if info.Size() == 0 {
		out.Write([]string{"flagged_on", "company", "role", "status", "result", "problem"})
	}
	out.Write([]string{web.now().Format(time.DateOnly), row["company"], row["role"], row["status"], row["result"], note})
	out.Flush()
	return out.Error()
}

func (web *Web) find(w http.ResponseWriter, r *http.Request) {
	// Reading the boards takes seconds, so do it before taking the lock.
	boards, err := allBoards(web.boards, web.foundPath)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	all, errs := FetchBoards(web.client, boards)
	for _, err := range errs {
		fmt.Fprintln(os.Stderr, "skipped", err)
	}
	web.lock.Lock()
	defer web.lock.Unlock()
	added, err := web.addJobs(Fitting(all))
	message := fmt.Sprintf("%d new jobs added under \"to apply\".", added)
	if len(errs) > 0 {
		message += fmt.Sprintf(" %d of %d boards could not be read: see the terminal.", len(errs), len(boards))
	}
	web.finish(w, r, message, err)
}

func (web *Web) addJobs(jobs []Job) (int, error) {
	log, err := OpenLog(web.logPath)
	if err != nil {
		return 0, err
	}
	picked := PickMixed(jobs, log.Entries(), newJobs)
	if len(picked) == 0 {
		return 0, nil
	}
	log.AddShown(picked, web.now())
	return len(picked), log.Save(web.logPath)
}

// finish sends the browser back to the table, which shows the message. After
// a redirect, reloading the page does not press the button again.
func (web *Web) finish(w http.ResponseWriter, r *http.Request, message string, err error) {
	web.message = message
	if err != nil {
		web.message = "Not done: " + err.Error()
	}
	back := "/"
	if _, query, found := strings.Cut(r.FormValue("back"), "?"); found {
		back = "/?" + query // only our own page, never another website
	}
	http.Redirect(w, r, back, http.StatusSeeOther)
}
