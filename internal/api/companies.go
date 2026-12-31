package api

import (
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/internal/app"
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
	ID             string        `json:"id"`
	Name           string        `json:"name"`
	KvK            string        `json:"kvk"`
	OnRegister     bool          `json:"onRegister"`
	Website        string        `json:"website"`
	WebsiteIsGuess bool          `json:"websiteIsGuess"`
	Note           string        `json:"note"`
	JobsPage       *jobsPage     `json:"jobsPage"`
	Jobs           []openJob     `json:"jobs"`
	Applications   []application `json:"applications"`
}

func (api *API) company(r *http.Request) (companyPage, error) {
	found, err := api.app.Company(r.Context(), r.PathValue("id"))
	if err != nil {
		return companyPage{}, err
	}
	shown := companyPage{
		ID: found.Sponsor.ID, Name: found.Sponsor.Name, KvK: found.Sponsor.KvK, OnRegister: found.OnRegister,
		Website: found.Website, WebsiteIsGuess: found.WebsiteIsGuess(), Note: found.Note, JobsPage: toJobsPage(found),
		Jobs: []openJob{}, Applications: []application{},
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
	return shown, nil
}

func toJobsPage(found app.Company) *jobsPage {
	if !found.HasPage() {
		return nil
	}
	page := &jobsPage{Address: found.Address()}
	if read := found.Read; read != nil {
		page.ReadAt, page.Jobs, page.Problem, page.Since = &read.At, read.Jobs, read.Problem, read.Since
	}
	return page
}
