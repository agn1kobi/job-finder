package web

import (
	"bytes"
	"compress/gzip"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"log/slog"
	"net"
	"net/http"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/agn1kobi/job-finder/internal/app"
	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/codehealth"
)

var (
	//go:embed data.html
	dataHTML string
	//go:embed history.html
	historyHTML string
)

type Server struct {
	app       *app.App
	gmail     Gmail
	code      codehealth.Code
	measuring chan struct{}

	lock    sync.Mutex
	message string
}

func New(app *app.App) *Server {
	return &Server{app: app, code: codehealth.Code{Dir: "."}, measuring: make(chan struct{}, 1)}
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
	mux.HandleFunc("GET /{$}", web.page(listHTML, web.list))
	mux.HandleFunc("GET /health", web.showHealth)
	mux.HandleFunc("POST /health/mistakes", web.makeMistakes)
	mux.HandleFunc("GET /data", web.page(dataHTML, func(r *http.Request) (any, error) { return web.app.Data(r.Context()) }))
	mux.HandleFunc("GET /application", web.page(historyHTML, web.history))
	mux.HandleFunc("GET "+proposalsPath, web.page(proposalsHTML, web.proposals))
	mux.HandleFunc("POST "+proposalsPath, web.decide)
	mux.HandleFunc("POST /mark", web.mark)
	mux.HandleFunc("POST /flag", web.flag)
	mux.HandleFunc("POST /find", web.find)
	mux.HandleFunc("POST /email", web.checkEmail)
	mux.HandleFunc("POST /backup", web.downloadBackup)
	return mux
}

func (web *Server) page(html string, load func(*http.Request) (any, error)) http.HandlerFunc {
	page := template.Must(template.New("page").Parse(html))
	return func(w http.ResponseWriter, r *http.Request) {
		data, err := load(r)
		if errors.Is(err, applog.ErrNotFound) {
			http.Error(w, err.Error(), http.StatusNotFound)
			return
		}
		if err != nil {
			slog.Error("page not loaded", "path", r.URL.Path, "error", err)
			http.Error(w, err.Error(), http.StatusInternalServerError)
			return
		}
		var content bytes.Buffer
		if err := page.Execute(&content, data); err != nil {
			slog.Error("page not made", "path", r.URL.Path, "error", err)
			http.Error(w, "This page could not be made.", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		sendSmall(w, r, content.Bytes())
	}
}

func sendSmall(w http.ResponseWriter, r *http.Request, content []byte) {
	w.Header().Set("Vary", "Accept-Encoding")
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.Write(content)
		return
	}
	w.Header().Set("Content-Encoding", "gzip")
	small := gzip.NewWriter(w)
	if _, err := small.Write(content); err != nil {
		slog.Error("page not sent", "path", r.URL.Path, "error", err)
	}
	small.Close()
}

func (web *Server) history(r *http.Request) (any, error) {
	id, err := idOf(r)
	if err != nil {
		return nil, err
	}
	return web.app.History(r.Context(), id)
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

func (web *Server) takeMessage() string {
	web.lock.Lock()
	defer web.lock.Unlock()
	message := web.message
	web.message = ""
	return message
}

func idOf(r *http.Request) (int64, error) {
	id, err := strconv.ParseInt(r.FormValue("id"), 10, 64)
	if err != nil {
		return 0, applog.ErrNotFound
	}
	return id, nil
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
