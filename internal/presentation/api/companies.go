package api

import (
	"net/http"
	"time"
)

type jobsPage struct {
	Address string     `json:"address"`
	ReadAt  *time.Time `json:"readAt"` // null when it was never read
	Jobs    int        `json:"jobs"`
	Problem string     `json:"problem"`
	Since   *time.Time `json:"since"`
}

type openJob struct {
	ID       string `json:"id"`
	Role     string `json:"role"`
	Link     string `json:"link"`
	Location string `json:"location"`
	PostedOn string `json:"postedOn"`
}

type companyPage struct {
	ID             string            `json:"id"`
	Name           string            `json:"name"`
	OtherNames     []string          `json:"otherNames"`
	KvK            string            `json:"kvk"`
	OnRegister     bool              `json:"onRegister"`
	Website        string            `json:"website"`
	WebsiteIsGuess bool              `json:"websiteIsGuess"`
	Note           string            `json:"note"`
	JobsPage       *jobsPage         `json:"jobsPage"`
	Jobs           []openJob         `json:"jobs"`
	Applications   []applicationJSON `json:"applications"`
	Similar        []sponsor         `json:"similar"`
}

type sponsor struct {
	ID   string `json:"id"`
	Name string `json:"name"`
	KvK  string `json:"kvk"`
}

func (api *API) company(r *http.Request) (companyPage, error) {
	return api.showCompany(r, r.PathValue("id"))
}

func (api *API) showCompany(r *http.Request, id string) (companyPage, error) {
	found, err := api.queries.Company(r.Context(), id)
	if err != nil {
		return companyPage{}, err
	}
	shown := companyPage{
		ID: found.ID, Name: found.Name, OtherNames: found.OtherNames, KvK: found.KvK, OnRegister: found.OnRegister,
		Website: found.Website, WebsiteIsGuess: found.WebsiteIsGuess, Note: found.Note, JobsPage: (*jobsPage)(found.JobsPage),
		Jobs: []openJob{}, Applications: []applicationJSON{}, Similar: []sponsor{},
	}
	for _, job := range found.Jobs {
		shown.Jobs = append(shown.Jobs, openJob(job))
	}
	for _, item := range found.Applications {
		shown.Applications = append(shown.Applications, applicationJSON(item))
	}
	for _, similar := range found.Similar {
		shown.Similar = append(shown.Similar, sponsor(similar))
	}
	return shown, nil
}

type joinRequest struct {
	Into string `json:"into"`
}

func (api *API) joinCompany(r *http.Request) (companyPage, error) {
	request, err := read[joinRequest](r)
	if err != nil {
		return companyPage{}, err
	}
	if err := api.commands.JoinCompany(r.Context(), r.PathValue("id"), request.Into); err != nil {
		return companyPage{}, err
	}
	return api.showCompany(r, request.Into)
}
