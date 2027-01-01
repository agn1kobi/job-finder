package api

import (
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/testdb"
)

func apiWithCompanyToCheck(t *testing.T) (*testAPI, string) {
	t.Helper()
	api := newAPI(t)
	api.exec(t, "INSERT INTO companies (id, name, kvk, website, checked_on) VALUES ($1, 'Example Software', '1', 'https://example.com', current_date)", testdb.ID(1))
	return api, "/api/companies/" + testdb.ID(1) + "/looked-at"
}

func TestCompaniesToCheck(t *testing.T) {
	api, _ := apiWithCompanyToCheck(t)
	if got := listOf(t, api, "?show=toCheck"); got.ToCheck != 1 || len(got.Companies) != 1 || !got.Companies[0].NeedsCheck {
		t.Errorf("got %+v", got)
	}
}

func TestTheSecondPageOfOneCompanyToCheckIsEmpty(t *testing.T) {
	api, _ := apiWithCompanyToCheck(t)
	if got := listOf(t, api, "?show=toCheck&page=2"); len(got.Companies) != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestACompanyThatILookedAtIsNotInTheListAnymore(t *testing.T) {
	api, address := apiWithCompanyToCheck(t)
	if got := decode[companyPage](t, api.ask(http.MethodPut, address, "")); got.LookedAt == nil || got.NeedsCheck {
		t.Errorf("got %+v", got)
	}
	if got := listOf(t, api, "?show=toCheck"); got.ToCheck != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestALookCanBeTakenBack(t *testing.T) {
	api, address := apiWithCompanyToCheck(t)
	api.ask(http.MethodPut, address, "")
	if got := decode[companyPage](t, api.ask(http.MethodDelete, address, "")); got.LookedAt != nil || !got.NeedsCheck {
		t.Errorf("got %+v", got)
	}
}

func TestLookingAtACompanyThatDoesNotExist(t *testing.T) {
	wantProblem(t, newAPI(t).ask(http.MethodPut, "/api/companies/"+testdb.ID(9)+"/looked-at", ""), http.StatusNotFound, "does not exist")
}
