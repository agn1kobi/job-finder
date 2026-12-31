package api

import (
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/testdb"
)

func listOf(t *testing.T, api *testAPI, asked string) companyList {
	t.Helper()
	return decode[companyList](t, api.ask(http.MethodGet, "/api/companies"+asked, ""))
}

func TestCompaniesShowWhatIDidThere(t *testing.T) {
	got := listOf(t, apiWithCompany(t), "?show=mine&search=example").Companies
	if len(got) != 1 || len(got[0].Applications) != 1 || got[0].Applications[0].Role != "Developer" {
		t.Errorf("got %+v", got)
	}
}

func TestCompaniesShowOnlyJobsThatFitAndAreNew(t *testing.T) {
	api := apiWithCompany(t)
	api.exec(t, `INSERT INTO jobs (company_id, role, url, location, open) VALUES
		($1, 'Backend Developer', 'https://example.com/3', 'Utrecht', true), ($1, 'Cook', 'https://example.com/4', 'Utrecht', true)`, testdb.ID(1))
	got := listOf(t, api, "?search=example").Companies
	if len(got) != 1 || len(got[0].Jobs) != 1 || got[0].Jobs[0].Role != "Backend Developer" {
		t.Errorf("got %+v", got)
	}
}

func TestCompaniesAreCounted(t *testing.T) {
	if got := listOf(t, apiWithCompany(t), ""); got.All != 2 || got.Mine != 2 || got.Broken != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestNoCompaniesIsAnEmptyListAndNotNull(t *testing.T) {
	if got := listOf(t, newAPI(t), "?search=nothing").Companies; got == nil {
		t.Error("the page would get null")
	}
}

func TestCompaniesRefuseAPageThatCannotBe(t *testing.T) {
	api := newAPI(t)
	for _, page := range []string{"0", "-1", "x", "99999999999"} {
		t.Run(page, func(t *testing.T) {
			wantProblem(t, api.ask(http.MethodGet, "/api/companies?page="+page, ""), http.StatusBadRequest, "right form")
		})
	}
}
