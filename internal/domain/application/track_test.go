package application

import (
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func TestEmailBeatsTheLinkedInDate(t *testing.T) {
	tests := []struct {
		name        string
		note        string
		result      mail.Result
		emailDate   string
		wantStage   Stage
		wantApplied string
	}{
		{"a rejection from before that day counts", "list 2", mail.Rejected, "2026-11-20", Rejected, "2026-12-29"},
		{"a confirmation gives the real date", "list 2", mail.Waiting, "2026-11-20", Applied, "2026-11-20"},
		{"a rejection from before the first of them does not count", "list 2", mail.Rejected, "2026-11-10", Applied, "2026-12-29"},
		{"a row that came from an email already has the real date", "from Gmail", mail.Rejected, "2026-11-20", Applied, "2026-12-29"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := time.Parse(time.DateOnly, tt.emailDate)
			if err != nil {
				t.Fatal(err)
			}
			row := &Application{Company: "Example", Role: "Developer", Stage: Applied, DateApplied: "2026-12-29", Note: tt.note}
			log := &Log{Applications: []*Application{row}}
			log.Apply([]mail.Update{{Company: "Example", Role: "Developer", Result: tt.result, Email: mail.Email{Date: date}}})
			if row.Stage != tt.wantStage || row.DateApplied != tt.wantApplied {
				t.Errorf("got %s, applied %s; want %s, applied %s", row.Stage, row.DateApplied, tt.wantStage, tt.wantApplied)
			}
		})
	}
}

func TestApply(t *testing.T) {
	on := func(day int, company, role string, result mail.Result) mail.Update {
		return mail.Update{Company: company, Role: role, Result: result, Email: mail.Email{Date: time.Date(2026, 12, day, 12, 0, 0, 0, time.UTC)}}
	}
	applied := func(role, date string) *Application {
		return &Application{Company: "Example", Role: role, Stage: Applied, DateApplied: date}
	}
	interviewing := &Application{Company: "Example", Role: "Developer", Stage: InProgress, StageAt: "2026-12-04T12:00:00Z", DateApplied: "2026-12-01"}
	tests := []struct {
		name      string
		rows      []*Application
		updates   []mail.Update
		wantStage Stage
		wantRows  int
	}{
		{"rejection", []*Application{applied("Developer", "2026-12-01")},
			[]mail.Update{on(5, "Example", "Developer", mail.Rejected)}, Rejected, 1},
		{"no role, but only one application there", []*Application{applied("Developer", "2026-12-01")},
			[]mail.Update{on(5, "Example B.V.", "", mail.Rejected)}, Rejected, 1},
		{"no role and two applications: leave it", []*Application{applied("Developer", "2026-12-01"), applied("Tester", "2026-12-01")},
			[]mail.Update{on(5, "Example", "", mail.Rejected)}, Applied, 2},
		{"the newest email decides, in any order", []*Application{applied("Developer", "2026-12-01")},
			[]mail.Update{on(9, "Example", "Developer", mail.Rejected), on(5, "Example", "Developer", mail.Interview)}, Rejected, 1},
		{"a rejection from before you applied again", []*Application{applied("Developer", "2026-12-20")},
			[]mail.Update{on(5, "Example", "Developer", mail.Rejected)}, Applied, 1},
		{"a confirmation does not undo an interview", []*Application{interviewing},
			[]mail.Update{on(5, "Example", "Developer", mail.Waiting)}, InProgress, 1},
		{"unknown application becomes a new row", []*Application{applied("Developer", "2026-12-01")},
			[]mail.Update{on(5, "Example", "Tester", mail.Waiting)}, Applied, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := &Log{Applications: tt.rows}
			log.Apply(tt.updates)
			if got := log.Applications[0].Stage; got != tt.wantStage {
				t.Errorf("stage = %q, want %q", got, tt.wantStage)
			}
			if len(log.Applications) != tt.wantRows {
				t.Errorf("%d rows, want %d", len(log.Applications), tt.wantRows)
			}
		})
	}
}

func afterEmail(row Application, result mail.Result) Application {
	log := &Log{Applications: []*Application{&row}}
	log.Apply([]mail.Update{{Company: "Example", Role: "Tester", Result: result, Email: mail.Email{Date: time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)}}})
	return row
}

func TestAnEmailFillsInTheRole(t *testing.T) {
	if got := afterEmail(Application{Company: "Example", Stage: Applied}, mail.Rejected); got.Role != "Tester" || got.Stage != Rejected {
		t.Errorf("got %+v", got)
	}
}

func TestAConfirmationFillsInTheDate(t *testing.T) {
	if got := afterEmail(Application{Company: "Example", Stage: Applied}, mail.Waiting).DateApplied; got != "2026-12-05" {
		t.Errorf("got %q", got)
	}
}

func TestAConfirmationKeepsTheDateYouKnow(t *testing.T) {
	if got := afterEmail(Application{Company: "Example", Stage: Applied, DateApplied: "2026-12-04"}, mail.Waiting).DateApplied; got != "2026-12-04" {
		t.Errorf("got %q", got)
	}
}

func TestAnEmailCanStillChangeAnApplicationYouGaveUpOn(t *testing.T) {
	if got := afterEmail(Application{Company: "Example", Stage: Rejected}, mail.Interview); got.Role != "Tester" || got.Stage != InProgress {
		t.Errorf("got %+v", got)
	}
}

func TestTheMomentOfApplyingIsThatOfTheConfirmation(t *testing.T) {
	log := &Log{}
	log.Apply([]mail.Update{emailOn(20, mail.Waiting)})
	if got := log.Applications[0]; got.DateApplied != "2026-12-20" || got.AppliedAt != "2026-12-20T09:00:00Z" {
		t.Errorf("got %q and %q", got.DateApplied, got.AppliedAt)
	}
}
