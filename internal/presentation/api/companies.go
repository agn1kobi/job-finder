package api

import (
	"cmp"
	"net/http"
	"strconv"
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
	OtherNames     []string          `json:"otherNames"`
	KvK            string            `json:"kvk"`
	OnRegister     bool              `json:"onRegister"`
	Website        string            `json:"website"`
	WebsiteIsGuess bool              `json:"websiteIsGuess"`
	Note           string            `json:"note"`
	LookedAt       *time.Time        `json:"lookedAt"`
	NeedsCheck     bool              `json:"needsCheck"`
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
	return toCompany(found), nil
}

func toCompany(found query.Company) companyPage {
	shown := companyPage{
		ID: found.ID, Name: found.Name, OtherNames: found.OtherNames, KvK: found.KvK, OnRegister: found.OnRegister,
		Website: found.Website, WebsiteIsGuess: found.WebsiteIsGuess, Note: found.Note, LookedAt: found.LookedAt, NeedsCheck: found.NeedsCheck, JobsPage: (*jobsPage)(found.JobsPage),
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
	return shown
}

type companyList struct {
	All       int           `json:"all"`
	Mine      int           `json:"mine"`
	Broken    int           `json:"broken"`
	Refused   int           `json:"refused"`
	ToCheck   int           `json:"toCheck"`
	PageSize  int           `json:"pageSize"`
	Companies []companyPage `json:"companies"`
}

func (api *API) companies(r *http.Request) (companyList, error) {
	asked := r.URL.Query()
	page, err := strconv.Atoi(cmp.Or(asked.Get("page"), "1"))
	if err != nil || page < 1 || page > lastPage {
		return companyList{}, errUnreadable
	}
	found, err := api.queries.Companies(r.Context(), cmp.Or(asked.Get("show"), "all"), asked.Get("search"), page)
	list := companyList{All: found.All, Mine: found.Mine, Broken: found.Broken, Refused: found.Refused, ToCheck: found.ToCheck, PageSize: query.CompaniesOnAPage, Companies: []companyPage{}}
	for _, one := range found.Companies {
		list.Companies = append(list.Companies, toCompany(one))
	}
	return list, err
}

type websiteRequest struct {
	Website string `json:"website"`
}

func (api *API) correctWebsite(r *http.Request) (companyPage, error) {
	request, err := read[websiteRequest](r)
	if err != nil {
		return companyPage{}, err
	}
	if err := api.commands.CorrectWebsite(r.Context(), r.PathValue("id"), request.Website); err != nil {
		return companyPage{}, err
	}
	return api.company(r)
}

func (api *API) lookAtCompany(r *http.Request) (companyPage, error) { return api.setLook(r, true) }

func (api *API) forgetLook(r *http.Request) (companyPage, error) { return api.setLook(r, false) }

func (api *API) setLook(r *http.Request, looked bool) (companyPage, error) {
	if err := api.commands.LookedAt(r.Context(), r.PathValue("id"), looked); err != nil {
		return companyPage{}, err
	}
	return api.company(r)
}

const lastPage = 1_000_000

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
