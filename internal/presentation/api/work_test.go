package api

import (
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

func TestAClickAnswersBeforeTheWorkIsDone(t *testing.T) {
	for path, want := range map[string]string{
		"/api/jobs/refresh":  `[{"kind":"jobs","running":true,"waiting":true,"done":0,"total":0,"found":0,"problem":"","silent":false}]`,
		"/api/email/check":   `[{"kind":"email","running":true,"waiting":true,"done":0,"total":0,"found":0,"problem":"","silent":false}]`,
		"/api/websites/find": `[{"kind":"websites","running":true,"waiting":true,"done":0,"total":0,"found":0,"problem":"","silent":false}]`,
	} {
		t.Run(path, func(t *testing.T) {
			if got := newAPI(t).ask(http.MethodPost, path, "").Body.String(); got != want {
				t.Errorf("got %s", got)
			}
		})
	}
}

func TestTheQueueDoesTheWork(t *testing.T) {
	api := newAPI(t)
	addCompany(t, api)
	api.outside.jobs = []vacancy.Job{{Role: "Backend Engineer", Location: "Utrecht", URL: "https://example.com/2"}}
	api.ask(http.MethodPost, "/api/jobs/refresh", "")
	if got := api.ask(http.MethodPost, api.outside.asked[0], "").Code; got != http.StatusOK {
		t.Errorf("got %d", got)
	}
	if got := decode[[]work](t, api.ask(http.MethodGet, "/api/work", "")); got[0].Running || got[0].Found != 1 {
		t.Errorf("got %+v", got)
	}
}

func TestTheQueueHearsThatAPartFailed(t *testing.T) {
	api := newAPI(t)
	api.ask(http.MethodPost, "/api/email/check", "")
	api.outside.err = errors.New("Gmail is down")
	if got := api.ask(http.MethodPost, api.outside.asked[0], "").Code; got == http.StatusOK {
		t.Error("the queue would not ask again")
	}
	if got := decode[[]work](t, api.ask(http.MethodGet, "/api/work", "")); !got[0].Running || got[0].Problem != "Gmail is down" {
		t.Errorf("got %+v", got)
	}
}

func TestAPartMustBeANumber(t *testing.T) {
	if got := newAPI(t).ask(http.MethodPost, "/queue/a/b", "").Code; got != http.StatusBadRequest {
		t.Errorf("got %d", got)
	}
}

func TestFindingJobsAnswersWithHowManyWereAdded(t *testing.T) {
	api := newAPI(t)
	addCompany(t, api)
	api.outside.jobs = []vacancy.Job{{
		Role:     "Backend Engineer",
		Location: "Utrecht",
		URL:      "https://example.com/2",
		PostedOn: time.Now(),
	}}
	api.ask(http.MethodPost, "/api/jobs/refresh", "")
	api.ask(http.MethodPost, api.outside.asked[0], "")
	for _, want := range []int{1, 0} {
		if got := decode[foundJobs](t, api.ask(http.MethodPost, "/api/jobs/find", "")); got.Added != want {
			t.Errorf("got %d, want %d", got.Added, want)
		}
	}
}

func TestFindingJobsWithoutDateAnswersWithHowManyWereAdded(t *testing.T) {
	api := newAPI(t)
	addCompany(t, api)
	api.outside.jobs = []vacancy.Job{{Role: "Backend Engineer", Location: "Utrecht", URL: "https://example.com/2"}}
	api.ask(http.MethodPost, "/api/jobs/refresh", "")
	api.ask(http.MethodPost, api.outside.asked[0], "")
	if got := decode[foundJobs](t, api.ask(http.MethodPost, "/api/jobs/find?undated=true", "")); got.Added != 1 {
		t.Errorf("got %d, want 1", got.Added)
	}
}

func TestFindingNothingAnswersWithHowManyHaveNoDate(t *testing.T) {
	api := newAPI(t)
	addCompany(t, api)
	api.outside.jobs = []vacancy.Job{{Role: "Backend Engineer", Location: "Utrecht", URL: "https://example.com/2"}}
	api.ask(http.MethodPost, "/api/jobs/refresh", "")
	api.ask(http.MethodPost, api.outside.asked[0], "")
	if got := decode[foundJobs](t, api.ask(http.MethodPost, "/api/jobs/find", "")); got != (foundJobs{UndatedLeft: 1}) {
		t.Errorf("got %+v", got)
	}
}

func TestFindingAnUnknownTypeOfRoleIsRefused(t *testing.T) {
	wantProblem(t, newAPI(t).ask(http.MethodPost, "/api/jobs/find?type=cook", ""), http.StatusConflict, "not a type of role")
}
