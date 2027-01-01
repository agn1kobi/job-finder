package api

import (
	"context"
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
)

// apiWithUnclearEmail has two applications at one company, and a rejection that does not say for which.
func apiWithUnclearEmail(t *testing.T) *testAPI {
	t.Helper()
	api := newAPI(t,
		&application.Application{Company: "Example", Role: "Data Engineer", Stage: application.Applied, DateApplied: "2026-12-01"},
		&application.Application{Company: "Example", Role: "Tester", Stage: application.Applied, DateApplied: "2026-12-01"})
	api.exec(t, `INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw) VALUES
		('no', '', '2026-12-09', '', 'jobs@example.com', 'Your application', 'We regret to inform you.', '{}')`)
	linkAgain(t, api)
	return api
}

func linkAgain(t *testing.T, api *testAPI) {
	t.Helper()
	emails, err := repository.NewEmails(api.pool).All(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := api.log.ReadEmails(context.Background(), mail.ReadUpdates(emails)); err != nil {
		t.Fatal(err)
	}
}

func unclearIn(t *testing.T, api *testAPI) []unclearEmail {
	t.Helper()
	return decode[[]unclearEmail](t, api.ask(http.MethodGet, "/api/emails/unclear", ""))
}

func place(t *testing.T, api *testAPI, id string) applicationJSON {
	t.Helper()
	return decode[applicationJSON](t, api.ask(http.MethodPut, "/api/emails/no/application", `{"application":"`+id+`"}`))
}

func TestAnUnclearEmailNamesTheApplicationsAtItsCompany(t *testing.T) {
	if got := unclearIn(t, apiWithUnclearEmail(t)); len(got) != 1 || len(got[0].Applications) != 2 {
		t.Errorf("got %+v", got)
	}
}

func TestPlacingAnEmailChangesItsApplication(t *testing.T) {
	api := apiWithUnclearEmail(t)
	if got := place(t, api, api.stored(t)[1].ID); got.Role != "Tester" || got.Stage != "rejected" || got.Emails != 1 {
		t.Errorf("got %+v", got)
	}
}

func TestAPlacedEmailStaysAfterTheNextDownload(t *testing.T) {
	api := apiWithUnclearEmail(t)
	id := api.stored(t)[1].ID
	place(t, api, id)
	linkAgain(t, api)
	got := decode[applicationHistory](t, api.ask(http.MethodGet, "/api/applications/"+id, ""))
	if len(got.Emails) != 1 {
		t.Errorf("got %+v", got.Emails)
	}
}

func TestAPlacedEmailIsClear(t *testing.T) {
	api := apiWithUnclearEmail(t)
	place(t, api, api.stored(t)[1].ID)
	if got := unclearIn(t, api); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestAnIgnoredEmailIsNotShownAgain(t *testing.T) {
	api := apiWithUnclearEmail(t)
	api.ask(http.MethodPost, "/api/emails/no/ignore", "")
	linkAgain(t, api)
	if got := unclearIn(t, api); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestWithoutUnclearEmailsTheListIsEmpty(t *testing.T) {
	if got := newAPI(t).ask(http.MethodGet, "/api/emails/unclear", "").Body.String(); got != "[]" {
		t.Errorf("got %s", got)
	}
}

func TestAddingAnApplicationFromAnEmail(t *testing.T) {
	api := apiWithUnclearEmail(t)
	got := decode[applicationJSON](t, api.ask(http.MethodPost, "/api/emails/no/application", `{"company":"Bakery","role":"Cook"}`))
	if got.Company != "Bakery" || got.Role != "Cook" || got.Stage != "rejected" || got.Emails != 1 {
		t.Errorf("got %+v", got)
	}
}

func TestPlacingIsRefused(t *testing.T) {
	const unknown = "00000000-0000-0000-0000-000000000009"
	for name, tt := range map[string]struct {
		method, path, body string
		status             int
	}{
		"at an unknown application": {http.MethodPut, "/api/emails/no/application", `{"application":"` + unknown + `"}`, http.StatusNotFound},
		"for an unknown email":      {http.MethodPut, "/api/emails/x/application", `{"application":"` + unknown + `"}`, http.StatusConflict},
		"without a company":         {http.MethodPost, "/api/emails/no/application", `{"company":"","role":"Cook"}`, http.StatusConflict},
		"in the wrong form":         {http.MethodPut, "/api/emails/no/application", `no`, http.StatusBadRequest},
		"a new one, wrong form":     {http.MethodPost, "/api/emails/no/application", `no`, http.StatusBadRequest},
	} {
		t.Run(name, func(t *testing.T) {
			if got := apiWithUnclearEmail(t).ask(tt.method, tt.path, tt.body); got.Code != tt.status {
				t.Errorf("got %d %s, want %d", got.Code, got.Body, tt.status)
			}
		})
	}
}

func TestMovingAnEmailToAnotherApplication(t *testing.T) {
	api := apiWithUnclearEmail(t)
	rows := api.stored(t)
	place(t, api, rows[0].ID)
	place(t, api, rows[1].ID)
	linkAgain(t, api)
	if rows = api.stored(t); rows[0].Stage != application.Applied || rows[1].Stage != application.Rejected {
		t.Errorf("got %q and %q", rows[0].Stage, rows[1].Stage)
	}
}
