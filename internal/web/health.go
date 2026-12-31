package web

import (
	"context"
	_ "embed"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/mail"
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
	unmatched, err := web.unmatchedEmails(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := healthTemplate.Execute(w, map[string]any{
		"Data": data, "Tests": tests, "Broken": broken, "Unmatched": unmatched,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "health page:", err)
	}
}

// unmatchedEmails returns the emails with news about an application that we
// cannot find, newest first. It works them out again each time, so an email
// disappears once its application is in the log.
func (web *Server) unmatchedEmails(ctx context.Context) ([]mail.Update, error) {
	emails, err := web.emails.AboutApplications(ctx, time.Time{})
	if err != nil {
		return nil, err
	}
	log, err := web.log.Load(ctx)
	if err != nil {
		return nil, err
	}
	// This changes only our copy of the log. The mail command saves changes.
	_, unmatched := log.Apply(mail.ReadUpdates(emails))
	slices.Reverse(unmatched)
	return unmatched, nil
}
