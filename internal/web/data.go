package web

import (
	_ "embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"slices"
)

//go:embed data.html
var dataHTML string

var dataTemplate = template.Must(template.New("data").Parse(dataHTML))

func (web *Server) showData(w http.ResponseWriter, r *http.Request) {
	data, err := web.health.Report(r.Context(), web.now())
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
	slices.Reverse(unmatched)
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := dataTemplate.Execute(w, map[string]any{
		"Data": data, "Broken": broken, "Unmatched": unmatched,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "data page:", err)
	}
}
