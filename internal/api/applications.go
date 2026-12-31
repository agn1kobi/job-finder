package api

import (
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/internal/application/query"
	"github.com/agn1kobi/job-finder/internal/domain/application"
)

type applicationJSON struct {
	ID             string              `json:"id"`
	CompanyID      string              `json:"companyId"`
	Company        string              `json:"company"`
	Role           string              `json:"role"`
	Link           string              `json:"link"`
	GuessedWebsite string              `json:"guessedWebsite"`
	Note           string              `json:"note"`
	Stage          application.Stage   `json:"stage"`
	NextStages     []application.Stage `json:"nextStages"`
	FirstShown     string              `json:"firstShown"`
	DateApplied    string              `json:"dateApplied"`
	DaysWaiting    *int                `json:"daysWaiting"`
	WaitsLong      bool                `json:"waitsLong"`
	Emails         int                 `json:"emails"`
}

func toApplication(item query.Item) applicationJSON {
	row := item.Row
	shown := applicationJSON{
		ID: row.ID, CompanyID: row.CompanyID, Company: row.Company, Role: row.Role, Link: item.Link, GuessedWebsite: item.Guessed, Note: row.Note,
		Stage: row.Stage, NextStages: item.Next, FirstShown: row.FirstShown, DateApplied: row.DateApplied,
		WaitsLong: item.Long, Emails: item.Emails,
	}
	if item.Days >= 0 {
		shown.DaysWaiting = &item.Days
	}
	return shown
}

type applicationList struct {
	Applications []applicationJSON `json:"applications"`
}

func (api *API) applications(r *http.Request) (applicationList, error) {
	items, err := api.queries.AllApplications(r.Context())
	list := applicationList{Applications: []applicationJSON{}}
	for _, item := range items {
		list.Applications = append(list.Applications, toApplication(item))
	}
	return list, err
}

func (api *API) show(r *http.Request, id string) (applicationJSON, error) {
	item, err := api.queries.Application(r.Context(), id)
	if err != nil {
		return applicationJSON{}, err
	}
	return toApplication(item), nil
}

type linkedEmail struct {
	ID      string    `json:"id"`
	SentAt  time.Time `json:"sentAt"`
	From    string    `json:"from"`
	Subject string    `json:"subject"`
	Result  string    `json:"result"`
}

type applicationHistory struct {
	Application applicationJSON `json:"application"`
	Emails      []linkedEmail   `json:"emails"`
}

func (api *API) application(r *http.Request) (applicationHistory, error) {
	id := r.PathValue("id")
	row, err := api.show(r, id)
	if err != nil {
		return applicationHistory{}, err
	}
	history, err := api.queries.History(r.Context(), id)
	shown := applicationHistory{Application: row, Emails: []linkedEmail{}}
	for _, email := range history.Emails {
		shown.Emails = append(shown.Emails, toEmail(email.ID, email.SentAt, email.FromName, email.Subject, email.Result))
	}
	return shown, err
}

type stageRequest struct {
	Stage application.Stage `json:"stage"`
}

func (api *API) moveTo(r *http.Request) (applicationJSON, error) {
	request, err := read[stageRequest](r)
	if err != nil {
		return applicationJSON{}, err
	}
	changed, err := api.commands.MoveTo(r.Context(), r.PathValue("id"), request.Stage)
	if err != nil {
		return applicationJSON{}, err
	}
	return api.show(r, changed.ID)
}
