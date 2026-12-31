package api

import (
	"errors"
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

func TestDownloadRegisterAnswersWithTheNumberOfCompanies(t *testing.T) {
	api := newAPI(t)
	api.outside.sponsors = []vacancy.Sponsor{{Name: "Example"}, {Name: "Other"}}
	if got := api.ask(http.MethodPost, "/api/register/download", "").Body.String(); got != `{"companies":2}` {
		t.Errorf("got %s", got)
	}
}

func TestARegisterThatFails(t *testing.T) {
	api := newAPI(t)
	api.outside.err = errors.New("down")
	wantProblem(t, api.ask(http.MethodPost, "/api/register/download", ""), http.StatusInternalServerError, "Something went wrong")
}

func TestFindWebsitesSendsItsProgressAndThenTheResult(t *testing.T) {
	api := newAPI(t)
	api.outside.sponsors = []vacancy.Sponsor{{Name: "Example"}}
	api.ask(http.MethodPost, "/api/register/download", "")
	want := `{"done":1,"total":1}` + "\n" + `{"checked":1,"more":false}` + "\n"
	if got := api.ask(http.MethodPost, "/api/websites/find", "").Body.String(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestFindWebsitesSaysWhatWentWrong(t *testing.T) {
	api := newAPI(t)
	api.pool.Close()
	if got := api.ask(http.MethodPost, "/api/websites/find", "").Body.String(); got != `{"problem":"closed pool"}`+"\n" {
		t.Errorf("got %s", got)
	}
}
