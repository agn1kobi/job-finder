package web

import (
	_ "embed"
	"errors"
	"fmt"
	"net/http"

	"github.com/agn1kobi/job-finder/internal/app"
)

//go:embed proposals.html
var proposalsHTML string

const proposalsPath = "/proposals"

type proposalsPage struct {
	app.Proposals
	Message, Back string
}

func (web *Server) proposals(r *http.Request) (any, error) {
	proposals, err := web.app.Proposals(r.Context())
	if err != nil {
		return nil, err
	}
	return proposalsPage{proposals, web.takeMessage(), proposalsPath}, nil
}

// The form names the emails that you saw, so one that came in since then is never
// accepted unseen.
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
		app, err := web.app.AcceptEmails(r.Context(), emails)
		if err != nil {
			return "", err
		}
		return fmt.Sprintf("Saved: %s: %s is now %q.", app.Company, app.Role, app.Result), nil
	case "reject":
		return "Rejected. These emails will not propose this again.", web.app.RejectEmails(r.Context(), emails)
	}
	return "", errors.New("choose accept or reject")
}
