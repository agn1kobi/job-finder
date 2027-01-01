package application

import (
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func TestDaysWaiting(t *testing.T) {
	today := time.Date(2026, 12, 30, 23, 0, 0, 0, time.UTC)
	tests := []struct {
		name string
		row  *Application
		want int
	}{
		{"two days", &Application{Stage: Applied, DateApplied: "2026-12-28"}, 2},
		{"today", &Application{Stage: Applied, DateApplied: "2026-12-30"}, 0},
		{"no date", &Application{Stage: Applied}, -1},
		{"in progress, since the last news", &Application{Stage: InProgress, StageAt: "2026-12-25T15:00:00Z", DateApplied: "2026-12-01"}, 5},
		{"in progress, without the date of the news", &Application{Stage: InProgress, DateApplied: "2026-12-20"}, 10},
		{"has an answer", &Application{Stage: Rejected, DateApplied: "2026-12-28"}, -1},
	}
	for _, tt := range tests {
		if got := DaysWaiting(tt.row, today); got != tt.want {
			t.Errorf("%s: got %d, want %d", tt.name, got, tt.want)
		}
	}
}

func movedTo(t *testing.T, row Application, stage Stage) Application {
	t.Helper()
	if err := row.MoveTo(stage, time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)); err != nil {
		t.Fatal(err)
	}
	return row
}

func TestApplyingSetsTheDate(t *testing.T) {
	if got, want := movedTo(t, Application{Stage: ToApply}, Applied), (Application{Stage: Applied, DateApplied: "2026-12-30", AppliedAt: "2026-12-30T12:00:00Z"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestARejectionKeepsTheDateYouApplied(t *testing.T) {
	got := movedTo(t, Application{Stage: Applied, DateApplied: "2026-12-01"}, Rejected)
	if want := (Application{Stage: Rejected, StageAt: "2026-12-30T12:00:00Z", DateApplied: "2026-12-01"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func stageAfterRejectionAndInvitation(t *testing.T, invited time.Time) Stage {
	t.Helper()
	row := movedTo(t, Application{Company: "Example", Role: "Tester", Stage: Applied, DateApplied: "2026-11-01"}, Rejected)
	log := &Log{Applications: []*Application{&row}}
	log.Apply([]mail.Update{{Company: "Example", Role: "Tester", Result: mail.Interview, Email: mail.Email{Date: invited}}})
	return row.Stage
}

func TestAnOlderEmailDoesNotUndoAClick(t *testing.T) {
	if got := stageAfterRejectionAndInvitation(t, time.Date(2026, 12, 30, 11, 0, 0, 0, time.UTC)); got != Rejected {
		t.Errorf("got %q", got)
	}
}

func TestALateInvitationStillCounts(t *testing.T) {
	if got := stageAfterRejectionAndInvitation(t, time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)); got != InProgress {
		t.Errorf("got %q", got)
	}
}

func TestNotAppliedAfterAllRemovesTheDates(t *testing.T) {
	got := movedTo(t, Application{Stage: Applied, StageAt: "2026-12-02T12:00:00Z", DateApplied: "2026-12-01"}, ToApply)
	if want := (Application{Stage: ToApply}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestASkippedJobCanOnlyComeBack(t *testing.T) {
	row := Application{Stage: Skipped}
	if err := row.MoveTo(Rejected, time.Now()); err == nil || row.Stage != Skipped {
		t.Errorf("got %v and %+v, want it refused", err, row)
	}
}

func TestEveryStageHasANextOne(t *testing.T) {
	for _, stage := range Stages {
		if next := (&Application{Stage: stage}).NextStages(); len(next) == 0 {
			t.Errorf("%q is a dead end", stage)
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
		{"on the same day as the last result", &Application{Stage: Applied, StageAt: "2026-12-10T00:00:00Z"}, "rejected", "2026-12-10", true},
		{"on the day you applied", &Application{Stage: Applied, DateApplied: "2026-12-10"}, "rejected", "2026-12-10", true},
		{"earlier on the same day than the last result", &Application{Stage: InProgress, StageAt: "2026-12-10T15:00:00Z"}, "rejected", "2026-12-10", false},
		{"later on the same day than the last result", &Application{Stage: InProgress, StageAt: "2026-12-10T09:00:00Z"}, "rejected", "2026-12-10", true},
		{"a confirmation after a rejection", &Application{Stage: Rejected, StageAt: "2026-12-10T00:00:00Z"}, "waiting", "2026-12-11", true},
		{"a confirmation on the day of the rejection", &Application{Stage: Rejected, StageAt: "2026-12-10T00:00:00Z"}, "waiting", "2026-12-10", false},
		{"a confirmation after an interview", &Application{Stage: InProgress, StageAt: "2026-12-10T00:00:00Z"}, "waiting", "2026-12-11", false},
	}
	for _, tt := range tests {
		sent, err := time.Parse(time.DateOnly, tt.date)
		if err != nil {
			t.Fatal(err)
		}
		if got := isNews(tt.row, stageOf(mail.Result(tt.result)), sent.Add(12*time.Hour)); got != tt.want {
			t.Errorf("%s: got %v, want %v", tt.name, got, tt.want)
		}
	}
}

func TestAppliedRemembersTheMomentOfTheClick(t *testing.T) {
	row := &Application{Stage: ToApply}
	if err := row.MoveTo(Applied, time.Date(2026, 12, 31, 22, 55, 0, 0, time.UTC)); err != nil || row.AppliedAt != "2026-12-31T22:55:00Z" {
		t.Errorf("got %q and %v", row.AppliedAt, err)
	}
}

func TestBackToApplyForgetsTheMoment(t *testing.T) {
	row := &Application{Stage: Applied, DateApplied: "2026-12-31", AppliedAt: "2026-12-31T22:55:00Z"}
	if err := row.MoveTo(ToApply, time.Now()); err != nil || row.AppliedAt != "" {
		t.Errorf("got %q and %v", row.AppliedAt, err)
	}
}
