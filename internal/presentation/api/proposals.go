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

type emailNews struct {
	Proposals []proposal       `json:"proposals"`
	Unmatched []unmatchedEmail `json:"unmatched"`
}

type unmatchedEmail struct {
	linkedEmail
	Company      string   `json:"company"`
	Role         string   `json:"role"`
	Applications []string `json:"applications"` // the ids of those at that company
}

func (api *API) proposals(r *http.Request) (emailNews, error) {
	found, err := api.queries.EmailNews(r.Context())
	news := emailNews{Proposals: []proposal{}, Unmatched: []unmatchedEmail{}}
	for _, one := range found.Proposals {
		news.Proposals = append(news.Proposals, toProposal(one))
	}
	for _, email := range found.Unmatched {
		news.Unmatched = append(news.Unmatched, unmatchedEmail{linkedEmail(email.Email), email.Company, email.Role, email.Applications})
	}
	return news, err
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

type placeRequest struct {
	Application string `json:"application"`
}

func (api *API) placeEmail(r *http.Request) (applicationJSON, error) {
	request, err := read[placeRequest](r)
	if err != nil {
		return applicationJSON{}, err
	}
	if err := api.commands.PlaceEmail(r.Context(), r.PathValue("id"), request.Application); err != nil {
		return applicationJSON{}, err
	}
	return api.show(r, request.Application)
}

type addRequest struct {
	Company string `json:"company"`
	Role    string `json:"role"`
}

func (api *API) addFromEmail(r *http.Request) (applicationJSON, error) {
	request, err := read[addRequest](r)
	if err != nil {
		return applicationJSON{}, err
	}
	id, err := api.commands.AddFromEmail(r.Context(), r.PathValue("id"), request.Company, request.Role)
	if err != nil {
		return applicationJSON{}, err
	}
	return api.show(r, id)
}
