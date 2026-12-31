package api

import (
	"net/http"

	"github.com/agn1kobi/job-finder/internal/application/query"
)

type proposedState struct {
	Role        string `json:"role"`
	Stage       string `json:"stage"`
	DateApplied string `json:"dateApplied"`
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
	for _, one := range found {
		list.Proposals = append(list.Proposals, toProposal(one))
	}
	return list, err
}

func toProposal(found query.Proposal) proposal {
	shown := proposal{
		ApplicationID: found.ApplicationID, Company: found.Company, Role: found.Role,
		Before: (*proposedState)(found.Before), After: proposedState(found.After),
	}
	for _, email := range found.Emails {
		shown.Emails = append(shown.Emails, proposalEmail{linkedEmail(email.Email), email.Text})
	}
	return shown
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
	id, err := api.commands.AcceptEmails(r.Context(), request.Emails)
	if err != nil {
		return applicationJSON{}, err
	}
	return api.show(r, id)
}

func (api *API) reject(r *http.Request) (emailsRequest, error) {
	request, err := read[emailsRequest](r)
	if err != nil {
		return emailsRequest{}, err
	}
	return request, api.commands.RejectEmails(r.Context(), request.Emails)
}
