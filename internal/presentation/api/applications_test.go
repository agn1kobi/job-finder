package api

import (
	"net/http"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/application"
)

func waiting() *application.Application {
	return &application.Application{
		Company: "Example", Role: "Developer", Stage: application.Applied, FirstShown: "2026-11-01", DateApplied: "2026-11-02",
		Note: "https://example.com/1",
	}
}

func addEmail(t *testing.T, api *testAPI, id string) {
	t.Helper()
	api.exec(t, `INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw)
		VALUES ('first', '', '2026-12-01', '', 'jobs@example.com', 'Thank you', '', '{}')`)
	api.exec(t, "INSERT INTO email_links (email_id, application_id, company, role, result) VALUES ('first', $1, '', '', 'waiting')", id)
}

func TestApplicationsWithoutAny(t *testing.T) {
	if got := newAPI(t).ask(http.MethodGet, "/api/applications", "").Body.String(); got != `{"applications":[]}` {
		t.Errorf("got %s", got)
	}
}

func TestASuggestionShowsWhatIHaveAtThatCompany(t *testing.T) {
	api := newAPI(t, &application.Application{Company: "Example", Role: "Backend Engineer", Stage: application.ToApply}, waiting(),
		&application.Application{Company: "Example", Role: "Senior Backend Developer", Stage: application.Rejected})
	for _, got := range decode[applicationList](t, api.ask(http.MethodGet, "/api/applications", "")).Applications {
		if got.Role == "Backend Engineer" && (len(got.StagesThere) != 2 || got.SimilarRole != "Senior Backend Developer" || got.SimilarStage != "rejected") {
			t.Errorf("got %+v", got)
		}
	}
}

func TestApplicationsHaveEverythingTheListShows(t *testing.T) {
	api := newAPI(t, waiting())
	id, companyID := api.stored(t)[0].ID, api.stored(t)[0].CompanyID
	addEmail(t, api, id)
	want := `{"applications":[{"id":"` + id + `","companyId":"` + companyID + `","company":"Example","role":"Developer","link":"https://example.com/1","guessedWebsite":"",` +
		`"note":"https://example.com/1","stage":"applied","nextStages":["in progress","rejected","to apply"],"postedOn":"","firstShown":"2026-11-01",` +
		`"dateApplied":"2026-11-02","appliedAt":"","daysWaiting":58,"waitsLong":true,"emails":1,"duplicates":0,"stagesThere":null,"similarId":"","similarRole":"","similarStage":""}]}`
	if got := api.ask(http.MethodGet, "/api/applications", "").Body.String(); got != want {
		t.Errorf("got  %s\nwant %s", got, want)
	}
}

func TestNoDaysForAnApplicationThatDoesNotWait(t *testing.T) {
	api := newAPI(t, &application.Application{Company: "Example", Stage: application.ToApply})
	list := decode[applicationList](t, api.ask(http.MethodGet, "/api/applications", ""))
	if days := list.Applications[0].DaysWaiting; days != nil {
		t.Errorf("got %d days", *days)
	}
}

func TestAWebsiteIsOnlyAGuessWithoutProof(t *testing.T) {
	for proof, want := range map[string]string{"name": "https://example.com", "kvk": ""} {
		t.Run(proof, func(t *testing.T) {
			api := newAPI(t, &application.Application{Company: "Example", Stage: application.ToApply})
			api.exec(t, "UPDATE companies SET website = 'https://example.com', proof = $1", proof)
			list := decode[applicationList](t, api.ask(http.MethodGet, "/api/applications", ""))
			if got := list.Applications[0].GuessedWebsite; got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

func TestOneApplicationHasItsEmails(t *testing.T) {
	api := newAPI(t, waiting())
	id := api.stored(t)[0].ID
	addEmail(t, api, id)
	got := decode[applicationHistory](t, api.ask(http.MethodGet, "/api/applications/"+id, ""))
	if got.Application.ID != id || len(got.Emails) != 1 || got.Emails[0].Subject != "Thank you" || got.Emails[0].From != "jobs@example.com" {
		t.Errorf("got %+v", got)
	}
}

func TestAnApplicationThatDoesNotExist(t *testing.T) {
	answer := newAPI(t).ask(http.MethodGet, "/api/applications/none", "")
	wantProblem(t, answer, http.StatusNotFound, "does not exist")
}

func move(api *testAPI, id, body string) (status int, answer string) {
	got := api.ask(http.MethodPut, "/api/applications/"+id+"/stage", body)
	return got.Code, got.Body.String()
}

func TestMoveToAnotherStageIsSaved(t *testing.T) {
	api := newAPI(t, waiting())
	move(api, api.stored(t)[0].ID, `{"stage":"in progress"}`)
	if got := api.stored(t)[0].Stage; got != application.InProgress {
		t.Errorf("got %q", got)
	}
}

func TestMoveToAnotherStageAnswersWithTheNewRow(t *testing.T) {
	api := newAPI(t, waiting())
	_, answer := move(api, api.stored(t)[0].ID, `{"stage":"in progress"}`)
	if !strings.Contains(answer, `"stage":"in progress","nextStages":["applied","rejected"]`) {
		t.Errorf("got %s", answer)
	}
}

func TestMoveIsRefused(t *testing.T) {
	api := newAPI(t, waiting())
	id := api.stored(t)[0].ID
	for name, tt := range map[string]struct {
		id, body string
		status   int
	}{
		"a stage that does not fit":          {id, `{"stage":"skipped"}`, http.StatusConflict},
		"a stage that does not exist":        {id, `{"stage":"dancing"}`, http.StatusConflict},
		"an application that does not exist": {"none", `{"stage":"applied"}`, http.StatusNotFound},
		"text that is not JSON":              {id, `stage=applied`, http.StatusBadRequest},
		"a field that we do not know":        {id, `{"stage":"rejected","note":"x"}`, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			if status, answer := move(api, tt.id, tt.body); status != tt.status {
				t.Errorf("got %d %s, want %d", status, answer, tt.status)
			}
			if got := api.stored(t)[0].Stage; got != application.Applied {
				t.Errorf("the stage is now %q", got)
			}
		})
	}
}
