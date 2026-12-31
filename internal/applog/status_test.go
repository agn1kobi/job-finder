package applog

import (
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/mail"
)

func TestGroupOf(t *testing.T) {
	tests := []struct {
		status, result string
		want           Group
	}{
		{"to apply", "", ToApply},
		{"skip", "", NotApplied},
		{"exclude", "rejected", NotApplied},
		{"applied", "see role rows", NotApplied},
		{"applied", "", NoAnswer},
		{"applied", "waiting", NoAnswer},
		{"applied", "no email found", NoAnswer},
		{"applied", "rejected", Closed},
		{"applied", "rejected after interview", Closed},
		{"applied", "vacancy closed", Closed},
		{"applied", "not a sponsor", Closed},
		{"applied", "interviewing", InProgress},
		{"applied", "on hold", InProgress},
	}
	for _, tt := range tests {
		if got := GroupOf(Row{"status": tt.status, "result": tt.result}); got != tt.want {
			t.Errorf("GroupOf(%s, %q) = %q, want %q", tt.status, tt.result, got, tt.want)
		}
	}
}

func TestDaysWaiting(t *testing.T) {
	today := time.Date(2026, 12, 30, 23, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		row  Row
		want int
	}{
		{"two days", Row{"status": "applied", "date_applied": "2026-12-28"}, 2},
		{"today", Row{"status": "applied", "date_applied": "2026-12-30"}, 0},
		{"no date", Row{"status": "applied"}, -1},
		{"has an answer", Row{"status": "applied", "date_applied": "2026-12-28", "result": "rejected"}, -1},
	}
	for _, tt := range tests {
		if got := DaysWaiting(tt.row, today); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestOnlyASkippedRoleCanComeBack(t *testing.T) {
	tests := []struct {
		row  Row
		want []Action
	}{
		{Row{"status": "skip", "role": "Developer"}, []Action{MarkToApply}},
		{Row{"status": "skip"}, nil}, // a note about a company
		{Row{"status": "exclude", "role": "Developer"}, nil},
	}
	for _, tt := range tests {
		if got := ActionsFor(tt.row); !slices.Equal(got, tt.want) {
			t.Errorf("ActionsFor(%v) = %v, want %v", tt.row, got, tt.want)
		}
	}
}

func TestIsNews(t *testing.T) {
	tests := []struct {
		name   string
		row    Row
		result string
		date   string
		want   bool
	}{
		{"on the same day as the last result", Row{"result": "waiting", "result_date": "2026-12-10"}, "rejected", "2026-12-10", true},
		{"on the day you applied", Row{"result": "waiting", "date_applied": "2026-12-10"}, "rejected", "2026-12-10", true},
		{"a confirmation after a rejection", Row{"result": "rejected", "result_date": "2026-12-10"}, "waiting", "2026-12-11", true},
		{"a confirmation on the day of the rejection", Row{"result": "rejected", "result_date": "2026-12-10"}, "waiting", "2026-12-10", false},
		{"a confirmation after an interview", Row{"result": "interviewing", "result_date": "2026-12-10"}, "waiting", "2026-12-11", false},
	}
	for _, tt := range tests {
		if got := isNews(tt.row, mail.Result(tt.result), tt.date); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
