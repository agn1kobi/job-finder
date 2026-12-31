package api

import (
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func apiWithCompany(t *testing.T) *testAPI {
	t.Helper()
	api := newAPI(t, &applog.Application{Company: "Other", Role: "Tester", Stage: applog.Applied})
	api.exec(t, "INSERT INTO companies (id, name, kvk, board, slug) VALUES ($1, 'Example', '1', 'page', 'https://example.com/jobs')", testdb.ID(1))
	api.exec(t, `INSERT INTO jobs (company_id, role, url, location, open) VALUES
		($1, 'Developer', 'https://example.com/1', 'Utrecht', true), ($1, 'Closed Job', 'https://example.com/2', '', false)`, testdb.ID(1))
	api.exec(t, "INSERT INTO applications (company, company_id, role, stage, note) VALUES ('Example', $1, 'Developer', 'applied', '')", testdb.ID(1))
	return api
}

func companyOf(t *testing.T, api *testAPI) companyPage {
	t.Helper()
	return decode[companyPage](t, api.ask(http.MethodGet, "/api/companies/"+testdb.ID(1), ""))
}

func TestACompanyHasOnlyItsOpenJobs(t *testing.T) {
	if got := companyOf(t, apiWithCompany(t)).Jobs; len(got) != 1 || got[0].Role != "Developer" {
		t.Errorf("got %+v", got)
	}
}

func TestACompanyHasOnlyItsOwnApplications(t *testing.T) {
	if got := companyOf(t, apiWithCompany(t)).Applications; len(got) != 1 || got[0].Company != "Example" {
		t.Errorf("got %+v", got)
	}
}

func TestACompanyHasTheAddressOfItsJobsPage(t *testing.T) {
	if got := companyOf(t, apiWithCompany(t)).JobsPage; got == nil || got.Address != "https://example.com/jobs" || got.ReadAt != nil {
		t.Errorf("got %+v", got)
	}
}

func TestAnUnknownCompany(t *testing.T) {
	if got := newAPI(t).ask(http.MethodGet, "/api/companies/"+testdb.ID(9), "").Code; got != http.StatusNotFound {
		t.Errorf("got %d", got)
	}
}
