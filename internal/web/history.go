package web

import (
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"os"

	"github.com/agn1kobi/job-finder/internal/applog"
)

//go:embed history.html
var historyHTML string

var historyTemplate = template.Must(template.New("history").Parse(historyHTML))

// showHistory is the page with all emails about one application.
func (web *Server) showHistory(w http.ResponseWriter, r *http.Request) {
	app, emails, err := web.history(r)
	if errors.Is(err, applog.ErrNotFound) {
		http.Error(w, err.Error(), http.StatusNotFound)
		return
	}
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := historyTemplate.Execute(w, map[string]any{"App": app, "Emails": emails}); err != nil {
		fmt.Fprintln(os.Stderr, "history page:", err)
	}
}

func (web *Server) history(r *http.Request) (*applog.Application, []applog.LinkedEmail, error) {
	id, err := idOf(r)
	if err != nil {
		return nil, nil, err
	}
	log, err := web.log.Load(r.Context())
	if err != nil {
		return nil, nil, err
	}
	app, err := log.Find(id)
	if err != nil {
		return nil, nil, err
	}
	emails, err := web.log.Emails(r.Context(), id)
	return app, emails, err
}
