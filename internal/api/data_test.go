package api

import (
	"context"
	"net/http"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/testdb"
)

type fakeGmail time.Time

func (g fakeGmail) ConnectedSince(context.Context) (time.Time, error) { return time.Time(g), nil }

func statusOf(t *testing.T, api *testAPI) status {
	t.Helper()
	return decode[status](t, api.ask(http.MethodGet, "/api/status", ""))
}

func TestStatusSaysWhatIsMissing(t *testing.T) {
	if got := statusOf(t, newAPI(t)).Data; len(got) == 0 || !got[0].Bad || got[0].Text != `Email: never. Click "Check email"` {
		t.Errorf("got %+v", got)
	}
}

func TestStatusCountsTheProposals(t *testing.T) {
	if got := statusOf(t, apiWithProposals(t)).Proposals; got != 2 {
		t.Errorf("got %d", got)
	}
}

func TestStatusOfGmail(t *testing.T) {
	connected := time.Date(2026, 12, 31, 0, 0, 0, 0, time.UTC)
	for name, tt := range map[string]struct {
		gmail     Gmail
		canUse    bool
		connected bool
	}{
		"on this computer":     {nil, false, false},
		"online, not yet":      {fakeGmail{}, true, false},
		"online and connected": {fakeGmail(connected), true, true},
	} {
		t.Run(name, func(t *testing.T) {
			api := newAPI(t)
			api.Handler = New(api.app, tt.gmail).Routes()
			got := statusOf(t, api)
			if got.CanUseGmail != tt.canUse || (got.GmailConnected != nil) != tt.connected {
				t.Errorf("got %+v", got)
			}
		})
	}
}

func dataOf(t *testing.T, api *testAPI) data {
	t.Helper()
	return decode[data](t, api.ask(http.MethodGet, "/api/data", ""))
}

func TestDataHasEmptyListsAndNotNull(t *testing.T) {
	got := dataOf(t, newAPI(t))
	if got.BrokenPages == nil || got.CompanyNotes == nil || got.UnmatchedEmails == nil {
		t.Errorf("got %+v", got)
	}
}

func TestDataHasTheNotesAboutCompanies(t *testing.T) {
	api := newAPI(t)
	api.exec(t, "INSERT INTO companies (name, kvk, avoid, note) VALUES ('Example', '', true, 'needs Dutch')")
	if got := dataOf(t, api).CompanyNotes; len(got) != 1 || got[0] != (companyNote{"Example", "needs Dutch", true}) {
		t.Errorf("got %+v", got)
	}
}

func TestDataHasTheJobsPagesThatBroke(t *testing.T) {
	api := newAPI(t)
	api.exec(t, "INSERT INTO companies (id, name, kvk, board, slug) VALUES ($1, 'Example', '', 'page', 'https://example.com/jobs')", testdb.ID(1))
	api.exec(t, "INSERT INTO boards (company_id, last_jobs, failures, failing_since, problem) VALUES ($1, 3, 9, '2026-12-01', 'down')", testdb.ID(1))
	got := dataOf(t, api).BrokenPages
	if len(got) != 1 || got[0].Address != "https://example.com/jobs" || got[0].JobsBefore != 3 || got[0].Problem != "down" {
		t.Errorf("got %+v", got)
	}
}
