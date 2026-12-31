package api

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
)

// apiWithProposals has one application with two emails, and an email about a new one.
func apiWithProposals(t *testing.T) *testAPI {
	t.Helper()
	api := newAPI(t, &application.Application{Company: "Example", Role: "Data Engineer", Stage: application.Applied, DateApplied: "2026-12-01"})
	api.exec(t, `INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw) VALUES
		('invite', '', '2026-12-05', '', 'jobs@example.com', 'Your application for Data Engineer', 'We invite you to an interview.', '{}'),
		('no', '', '2026-12-09', '', 'jobs@example.com', 'Your application for Data Engineer', 'We regret to inform you.', '{}'),
		('new', '', '2026-12-10', '', 'jobs@other.example', 'Your application for Software Tester', 'Thank you for applying.', '{}')`)
	emails, err := repository.NewEmails(api.pool).AboutApplications(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := api.log.LinkEmails(context.Background(), mail.ReadUpdates(emails)); err != nil {
		t.Fatal(err)
	}
	return api
}

func proposalsOf(t *testing.T, api *testAPI) []proposal {
	t.Helper()
	return decode[emailNews](t, api.ask(http.MethodGet, "/api/proposals", "")).Proposals
}

func stagesOf(t *testing.T, api *testAPI) string {
	t.Helper()
	var stages []string
	for _, row := range api.stored(t) {
		stages = append(stages, string(row.Stage))
	}
	return strings.Join(stages, ", ")
}

func TestNoProposals(t *testing.T) {
	if got := newAPI(t).ask(http.MethodGet, "/api/proposals", "").Body.String(); got != `{"proposals":[],"unmatched":[]}` {
		t.Errorf("got %s", got)
	}
}

func TestAProposalShowsWhatChanges(t *testing.T) {
	got := proposalsOf(t, apiWithProposals(t))[0]
	if got.Before == nil || got.Before.Stage != "applied" || got.After.Stage != "rejected" {
		t.Errorf("got %+v", got)
	}
}

func TestAProposalHasTheTextOfItsEmails(t *testing.T) {
	got := proposalsOf(t, apiWithProposals(t))[0].Emails
	if len(got) != 2 || got[1].ID != "no" || got[1].Text != "We regret to inform you." || got[1].From != "jobs@example.com" {
		t.Errorf("got %+v", got)
	}
}

func TestAProposalForANewApplicationHasNoBefore(t *testing.T) {
	if got := proposalsOf(t, apiWithProposals(t))[1]; got.Before != nil || got.After.Stage != "applied" {
		t.Errorf("got %+v", got)
	}
}

func TestADecisionAboutEmails(t *testing.T) {
	for name, tt := range map[string]struct {
		decision, body string
		status         int
		stages         string
		left           int
	}{
		"accept":                   {"accept", `{"emails":["invite","no"]}`, http.StatusOK, "rejected", 1},
		"accept only what you saw": {"accept", `{"emails":["invite"]}`, http.StatusOK, "in progress", 2},
		"accept a new application": {"accept", `{"emails":["new"]}`, http.StatusOK, "applied, applied", 1},
		"accept an unknown email":  {"accept", `{"emails":["x"]}`, http.StatusConflict, "applied", 2},
		"accept something unclear": {"accept", `invite`, http.StatusBadRequest, "applied", 2},
		"reject":                   {"reject", `{"emails":["invite","no"]}`, http.StatusOK, "applied", 1},
		"reject the last one only": {"reject", `{"emails":["no"]}`, http.StatusOK, "applied", 2},
		"reject something unclear": {"reject", `no`, http.StatusBadRequest, "applied", 2},
	} {
		t.Run(name, func(t *testing.T) {
			api := apiWithProposals(t)
			if got := api.ask(http.MethodPost, "/api/proposals/"+tt.decision, tt.body); got.Code != tt.status {
				t.Errorf("got %d %s, want %d", got.Code, got.Body, tt.status)
			}
			if got := stagesOf(t, api); got != tt.stages {
				t.Errorf("stages are %q, want %q", got, tt.stages)
			}
			if got := len(proposalsOf(t, api)); got != tt.left {
				t.Errorf("%d proposals are left, want %d", got, tt.left)
			}
		})
	}
}

func TestAcceptAnswersWithTheChangedApplication(t *testing.T) {
	got := decode[applicationJSON](t, apiWithProposals(t).ask(http.MethodPost, "/api/proposals/accept", `{"emails":["new"]}`))
	if got.Stage != "applied" || got.Role != "Software Tester" || got.Emails != 1 {
		t.Errorf("got %+v", got)
	}
}

func TestAnEmailThatFitsNoApplicationIsUnmatched(t *testing.T) {
	api := apiWithProposals(t)
	api.exec(t, "UPDATE email_links SET company = '', role = '' WHERE email_id = 'new'")
	got := decode[emailNews](t, api.ask(http.MethodGet, "/api/proposals", "")).Unmatched
	if len(got) != 1 || got[0].ID != "new" {
		t.Errorf("got %+v", got)
	}
}
