package api

import (
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agn1kobi/job-finder/internal/testdb"
)

func correct(api *testAPI, website string) *httptest.ResponseRecorder {
	return api.ask(http.MethodPut, "/api/companies/"+testdb.ID(1)+"/website", `{"website":"`+website+`"}`)
}

func TestCorrectingAWebsiteFindsItsJobsPage(t *testing.T) {
	got := decode[companyPage](t, correct(apiWithCompany(t), "example.org"))
	if got.Website != "https://example.org" || got.WebsiteIsGuess || got.JobsPage == nil || got.JobsPage.Address != "https://example.org/jobs" {
		t.Errorf("got %+v", got)
	}
}

func TestTheJobsOfTheOldWebsiteAreGone(t *testing.T) {
	if got := decode[companyPage](t, correct(apiWithCompany(t), "example.org")); len(got.Jobs) != 0 {
		t.Errorf("got %+v", got.Jobs)
	}
}

func TestAWebsiteThatCannotBeReadIsStillSaved(t *testing.T) {
	api := apiWithCompany(t)
	api.outside.err = errors.New("403")
	wantProblem(t, correct(api, "example.org"), http.StatusConflict, "is saved, but")
	if got := companyOf(t, api); got.Website != "https://example.org" || got.JobsPage != nil {
		t.Errorf("got %+v", got)
	}
}

func TestSomethingElseThanAWebsiteIsRefused(t *testing.T) {
	wantProblem(t, correct(apiWithCompany(t), "no website"), http.StatusConflict, "not the address of a website")
}

func TestTheWebsiteOfAnUnknownCompany(t *testing.T) {
	wantProblem(t, correct(newAPI(t), "example.org"), http.StatusNotFound, "does not exist")
}
