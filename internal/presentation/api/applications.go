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
	PostedOn       string   `json:"postedOn"`
	FirstShown     string   `json:"firstShown"`
	DateApplied    string   `json:"dateApplied"`
	AppliedAt      string   `json:"appliedAt"`
	DaysWaiting    *int     `json:"daysWaiting"`
	WaitsLong      bool     `json:"waitsLong"`
	Emails         int      `json:"emails"`
	Duplicates     int      `json:"duplicates"`
	StagesThere    []string `json:"stagesThere"`
	SimilarID      string   `json:"similarId"`
	SimilarRole    string   `json:"similarRole"`
	SimilarStage   string   `json:"similarStage"`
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
	Application applicationJSON   `json:"application"`
	Duplicates  []applicationJSON `json:"duplicates"`
	Emails      []linkedEmail     `json:"emails"`
}

func (api *API) application(r *http.Request) (applicationHistory, error) {
	history, err := api.queries.History(r.Context(), r.PathValue("id"))
	shown := applicationHistory{Application: applicationJSON(history.Application), Duplicates: []applicationJSON{}, Emails: []linkedEmail{}}
	for _, duplicate := range history.Duplicates {
		shown.Duplicates = append(shown.Duplicates, applicationJSON(duplicate))
	}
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

type duplicateRequest struct {
	Original string `json:"original"`
}

// markDuplicate answers the original, because the duplicate leaves the list.
func (api *API) markDuplicate(r *http.Request) (applicationJSON, error) {
	request, err := read[duplicateRequest](r)
	if err != nil {
		return applicationJSON{}, err
	}
	original, err := api.commands.MarkDuplicate(r.Context(), r.PathValue("id"), request.Original)
	if err != nil {
		return applicationJSON{}, err
	}
	return api.show(r, original)
}

func (api *API) unmarkDuplicate(r *http.Request) (applicationJSON, error) {
	id := r.PathValue("id")
	if err := api.commands.UnmarkDuplicate(r.Context(), id); err != nil {
		return applicationJSON{}, err
	}
	return api.show(r, id)
}
