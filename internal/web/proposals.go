package web

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"os"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/mail"
)

//go:embed proposals.html
var proposalsHTML string

var proposalsTemplate = template.Must(template.New("proposals").Parse(proposalsHTML))

const proposalsPath = "/proposals"

// proposals works out what the stored emails would change, and which emails
// fit no application. It only changes a copy of the log, so nothing is saved.
func (web *Server) proposals(ctx context.Context) (changes []*applog.Change, unmatched []mail.Update, err error) {
	updates, err := web.log.Updates(ctx)
	if err != nil {
		return nil, nil, err
	}
	log, err := web.log.Load(ctx)
	if err != nil {
		return nil, nil, err
	}
	changes, unmatched = log.Apply(updates)
	return changes, unmatched, nil
}

// showProposals is the page where you accept or reject each change.
func (web *Server) showProposals(w http.ResponseWriter, r *http.Request) {
	changes, _, err := web.proposals(r.Context())
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	var ids []string
	for _, change := range changes {
		for _, update := range change.Updates {
			ids = append(ids, update.Email.ID)
		}
	}
	texts, err := web.log.Texts(r.Context(), ids)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	if err := proposalsTemplate.Execute(w, map[string]any{
		"Changes": changes, "Texts": texts, "Message": web.takeMessage(), "Back": proposalsPath,
	}); err != nil {
		fmt.Fprintln(os.Stderr, "proposals page:", err)
	}
}

// decide handles the accept and reject buttons. The form names the emails that
// you saw, so an email that came in since then is never accepted unseen.
func (web *Server) decide(w http.ResponseWriter, r *http.Request) {
	message, err := web.decideEmails(r)
	web.finish(w, r, message, err)
}

func (web *Server) decideEmails(r *http.Request) (message string, err error) {
	if err := r.ParseForm(); err != nil {
		return "", err
	}
	emails := r.PostForm["email"]
	switch r.PostForm.Get("decision") {
	case "accept":
		app, err := web.log.Accept(r.Context(), emails)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Saved: %s: %s is now %q.", app.Company, app.Role, app.Result), nil
	case "reject":
		return "Rejected. These emails will not propose this again.", web.log.Reject(r.Context(), emails)
	}
	return "", errors.New("choose accept or reject")
}
