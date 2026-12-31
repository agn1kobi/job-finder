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
		if got := GroupOf(&Application{Status: tt.status, Result: tt.result}); got != tt.want {
			t.Errorf("GroupOf(%s, %q) = %q, want %q", tt.status, tt.result, got, tt.want)
		}
	}
}

func TestDaysWaiting(t *testing.T) {
	today := time.Date(2026, 12, 30, 23, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		row  *Application
		want int
	}{
		{"two days", &Application{Status: "applied", DateApplied: "2026-12-28"}, 2},
		{"today", &Application{Status: "applied", DateApplied: "2026-12-30"}, 0},
		{"no date", &Application{Status: "applied"}, -1},
		{"has an answer", &Application{Status: "applied", DateApplied: "2026-12-28", Result: "rejected"}, -1},
	}
	for _, tt := range tests {
		if got := DaysWaiting(tt.row, today); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

func TestOnlyASkippedRoleCanComeBack(t *testing.T) {
	tests := []struct {
		row  *Application
		want []Action
	}{
		{&Application{Status: "skip", Role: "Developer"}, []Action{MarkToApply}},
		{&Application{Status: "skip"}, nil}, // a note about a company
		{&Application{Status: "exclude", Role: "Developer"}, nil},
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
		row    *Application
		result string
		date   string
		want   bool
	}{
		{"on the same day as the last result", &Application{Result: "waiting", ResultDate: "2026-12-10"}, "rejected", "2026-12-10", true},
		{"on the day you applied", &Application{Result: "waiting", DateApplied: "2026-12-10"}, "rejected", "2026-12-10", true},
		{"earlier on the same day than the last result", &Application{Result: "interviewing", ResultDate: "2026-12-10", ResultAt: "2026-12-10T15:00:00Z"}, "rejected", "2026-12-10", false},
		{"later on the same day than the last result", &Application{Result: "interviewing", ResultDate: "2026-12-10", ResultAt: "2026-12-10T09:00:00Z"}, "rejected", "2026-12-10", true},
		{"a confirmation after a rejection", &Application{Result: "rejected", ResultDate: "2026-12-10"}, "waiting", "2026-12-11", true},
		{"a confirmation on the day of the rejection", &Application{Result: "rejected", ResultDate: "2026-12-10"}, "waiting", "2026-12-10", false},
		{"a confirmation after an interview", &Application{Result: "interviewing", ResultDate: "2026-12-10"}, "waiting", "2026-12-11", false},
	}
	for _, tt := range tests {
		sent, err := time.Parse(time.DateOnly, tt.date)
		if err != nil {
			t.Fatal(err)
		}
		if got := isNews(tt.row, mail.Result(tt.result), sent.Add(12*time.Hour)); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}
