package web

import (
	_ "embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"slices"
)

//go:embed health.html
var healthHTML string

var healthTemplate = template.Must(template.New("health").Parse(healthHTML))

// showHealth is the page about the state of the data and the tests. Everything
// on it comes from the database, so it is never older than the last measurement.
func (web *Server) showHealth(w http.ResponseWriter, r *http.Request) {
	data, err := web.health.Report(r.Context(), web.now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	tests, err := web.health.Measurements(r.Context(), web.now())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	broken, err := web.jobs.BrokenBoards(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	_, unmatched, err := web.proposals(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	slices.Reverse(unmatched) // newest first
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := healthTemplate.Execute(w, map[string]any{
		"Data": data, "Tests": tests, "Broken": broken, "Unmatched": unmatched,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "health page:", err)
	}
}
