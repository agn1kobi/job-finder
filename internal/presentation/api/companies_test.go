package api

import (
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func apiWithCompany(t *testing.T) *testAPI {
	t.Helper()
	api := newAPI(t, &application.Application{Company: "Other", Role: "Tester", Stage: application.Applied})
	api.exec(t, "INSERT INTO companies (id, name, kvk, board, slug) VALUES ($1, 'Example', '1', 'page', 'https://example.com/jobs')", testdb.ID(1))
	api.exec(t, `INSERT INTO jobs (company_id, role, url, location, open) VALUES
		($1, 'Developer', 'https://example.com/1', 'Utrecht', true), ($1, 'Closed Job', 'https://example.com/2', '', false)`, testdb.ID(1))
	api.exec(t, "INSERT INTO applications (company_id, role, stage, note) VALUES ($1, 'Developer', 'applied', '')", testdb.ID(1))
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

func TestACompanyShowsItsOtherNames(t *testing.T) {
	api := apiWithCompany(t)
	api.exec(t, "INSERT INTO company_names (company_id, name) VALUES ($1, 'Voorbeeld')", testdb.ID(1))
	if got := companyOf(t, api).OtherNames; len(got) != 1 || got[0] != "Voorbeeld" {
		t.Errorf("got %q", got)
	}
}

func TestACompanyWithoutOtherNamesHasAnEmptyList(t *testing.T) {
	if got := companyOf(t, apiWithCompany(t)).OtherNames; got == nil {
		t.Error("the page would get null")
	}
}

func TestAnUnknownCompany(t *testing.T) {
	if got := newAPI(t).ask(http.MethodGet, "/api/companies/"+testdb.ID(9), "").Code; got != http.StatusNotFound {
		t.Errorf("got %d", got)
	}
}

func join(t *testing.T, api *testAPI, into string) *httptest.ResponseRecorder {
	t.Helper()
	api.exec(t, "INSERT INTO companies (id, name, kvk, on_register) VALUES ($1, 'Example Holding', '', false)", testdb.ID(2))
	return api.ask(http.MethodPost, "/api/companies/"+testdb.ID(2)+"/join", `{"into":"`+into+`"}`)
}

func TestJoinShowsTheCompanyThatIsLeft(t *testing.T) {
	if got := decode[companyPage](t, join(t, apiWithCompany(t), testdb.ID(1))); got.ID != testdb.ID(1) {
		t.Errorf("got %+v", got)
	}
}

func TestJoinWithAnUnknownCompanyIsRefused(t *testing.T) {
	if got := join(t, apiWithCompany(t), testdb.ID(9)).Code; got != http.StatusConflict {
		t.Errorf("got %d", got)
	}
}

func TestACompanyOutsideTheRegisterHasSimilarOnes(t *testing.T) {
	api := newAPI(t, &application.Application{Company: "Example", Stage: application.Applied})
	api.exec(t, "INSERT INTO companies (name, kvk) VALUES ('Example Nederland B.V.', '1')")
	got := decode[companyPage](t, api.ask(http.MethodGet, "/api/companies/"+api.stored(t)[0].CompanyID, ""))
	if len(got.Similar) != 1 || got.Similar[0].Name != "Example Nederland B.V." {
		t.Errorf("got %+v", got.Similar)
	}
}
