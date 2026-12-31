package api

import (
	"cmp"
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/internal/application/query"
	"github.com/agn1kobi/job-finder/internal/domain/application"
)

type proposedState struct {
	Role        string            `json:"role"`
	Stage       application.Stage `json:"stage"`
	DateApplied string            `json:"dateApplied"`
}

type proposalEmail struct {
	linkedEmail
	Text string `json:"text"`
}

type proposal struct {
	ApplicationID string          `json:"applicationId"`
	Company       string          `json:"company"`
	Role          string          `json:"role"`
	Before        *proposedState  `json:"before"` // null for an application that is not in the list yet
	After         proposedState   `json:"after"`
	Emails        []proposalEmail `json:"emails"`
}

type proposalList struct {
	Proposals []proposal `json:"proposals"`
}

func (api *API) proposals(r *http.Request) (proposalList, error) {
	found, err := api.queries.Proposals(r.Context())
	list := proposalList{Proposals: []proposal{}}
	for _, change := range found.Changes {
		list.Proposals = append(list.Proposals, toProposal(change, found))
	}
	return list, err
}

func toProposal(change *application.Change, found query.Proposals) proposal {
	shown := proposal{
		ApplicationID: change.After.ID, Company: change.After.Company, Role: change.After.Role,
		After: proposedState{change.After.Role, change.After.Stage, change.After.DateApplied},
	}
	if !change.IsNew() {
		shown.Before = &proposedState{change.Before.Role, change.Before.Stage, change.Before.DateApplied}
	}
	for _, update := range change.Updates {
		email := update.Email
		shown.Emails = append(shown.Emails, proposalEmail{
			toEmail(email.ID, email.Date, cmp.Or(email.FromName, email.FromAddress), email.Subject, string(update.Result)), found.Texts[email.ID],
		})
	}
	return shown
}

func toEmail(id string, sentAt time.Time, from, subject, result string) linkedEmail {
	return linkedEmail{ID: id, SentAt: sentAt.UTC(), From: from, Subject: subject, Result: result}
}

// The request names the emails that you saw, so one that came in since then is never accepted unseen.
type emailsRequest struct {
	Emails []string `json:"emails"`
}

func (api *API) accept(r *http.Request) (applicationJSON, error) {
	request, err := read[emailsRequest](r)
	if err != nil {
		return applicationJSON{}, err
	}
	changed, err := api.commands.AcceptEmails(r.Context(), request.Emails)
	if err != nil {
		return applicationJSON{}, err
	}
	return api.show(r, changed.ID)
}

func (api *API) reject(r *http.Request) (emailsRequest, error) {
	request, err := read[emailsRequest](r)
	if err != nil {
		return emailsRequest{}, err
	}
	return request, api.commands.RejectEmails(r.Context(), request.Emails)
}
