package api

import (
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/internal/application/query"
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
		ID: found.Sponsor.ID, Name: found.Sponsor.Name, KvK: found.Sponsor.KvK, OnRegister: found.OnRegister,
		Website: found.Website, WebsiteIsGuess: found.WebsiteIsGuess(), Note: found.Note, JobsPage: toJobsPage(found),
		Jobs: []openJob{}, Applications: []applicationJSON{}, Similar: []sponsor{},
	}
	for _, job := range found.Jobs {
		posted := ""
		if !job.PostedOn.IsZero() {
			posted = job.PostedOn.Format(time.DateOnly)
		}
		shown.Jobs = append(shown.Jobs, openJob{job.ID, job.Role, job.URL, job.Location, posted})
	}
	for _, item := range found.Applications {
		shown.Applications = append(shown.Applications, toApplication(item))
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

func toJobsPage(found query.Company) *jobsPage {
	if !found.HasPage() {
		return nil
	}
	page := &jobsPage{Address: found.Address()}
	if read := found.Read; read != nil {
		page.ReadAt, page.Jobs, page.Problem, page.Since = &read.At, read.Jobs, read.Problem, read.Since
	}
	return page
}
