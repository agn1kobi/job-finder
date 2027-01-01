package api

import (
	"net/http"
	"time"
)

type applicationJSON struct {
	ID             string   `json:"id"`
	CompanyID      string   `json:"companyId"`
	Company        string   `json:"company"`
	Role           string   `json:"role"`
	Link           string   `json:"link"`
	GuessedWebsite string   `json:"guessedWebsite"`
	Note           string   `json:"note"`
	Stage          string   `json:"stage"`
	NextStages     []string `json:"nextStages"`
	FirstShown     string   `json:"firstShown"`
	DateApplied    string   `json:"dateApplied"`
	AppliedAt      string   `json:"appliedAt"`
	DaysWaiting    *int     `json:"daysWaiting"`
	WaitsLong      bool     `json:"waitsLong"`
	Emails         int      `json:"emails"`
}

type applicationList struct {
	Applications []applicationJSON `json:"applications"`
}

func (api *API) applications(r *http.Request) (applicationList, error) {
	items, err := api.queries.AllApplications(r.Context())
	list := applicationList{Applications: []applicationJSON{}}
	for _, item := range items {
		list.Applications = append(list.Applications, applicationJSON(item))
	}
	return list, err
}

func (api *API) show(r *http.Request, id string) (applicationJSON, error) {
	item, err := api.queries.Application(r.Context(), id)
	if err != nil {
		return applicationJSON{}, err
	}
	return applicationJSON(item), nil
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
	history, err := api.queries.History(r.Context(), r.PathValue("id"))
	shown := applicationHistory{Application: applicationJSON(history.Application), Emails: []linkedEmail{}}
	for _, email := range history.Emails {
		shown.Emails = append(shown.Emails, linkedEmail(email))
	}
	return shown, err
}

type stageRequest struct {
	Stage string `json:"stage"`
}

func (api *API) moveTo(r *http.Request) (applicationJSON, error) {
	request, err := read[stageRequest](r)
	if err != nil {
		return applicationJSON{}, err
	}
	id := r.PathValue("id")
	if err := api.commands.MoveTo(r.Context(), id, request.Stage); err != nil {
		return applicationJSON{}, err
	}
	return api.show(r, id)
}
