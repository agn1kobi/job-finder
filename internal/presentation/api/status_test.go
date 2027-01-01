package api

import (
	"context"
	"net/http"
	"testing"
	"time"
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

func TestStatusCountsTheUnclearEmails(t *testing.T) {
	if got := statusOf(t, apiWithUnclearEmail(t)).Unclear; got != 1 {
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
			api.Handler = New(api.commands, api.queries, tt.gmail).Routes()
			got := statusOf(t, api)
			if got.CanUseGmail != tt.canUse || (got.GmailConnected != nil) != tt.connected {
				t.Errorf("got %+v", got)
			}
		})
	}
}
