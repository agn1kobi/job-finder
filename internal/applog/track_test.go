package applog

import (
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/mail"
)

// Applications from LinkedIn were all marked on one day, long after the real
// date. For those, the emails know better.
func TestEmailBeatsTheLinkedInDate(t *testing.T) {
	tests := []struct {
		name        string
		note        string
		result      mail.Result
		emailDate   string
		wantResult  string
		wantApplied string
	}{
		{"a rejection from before that day counts", "list 2", mail.Rejected, "2026-11-20", "rejected", "2026-12-29"},
		{"a confirmation gives the real date", "list 2", mail.Waiting, "2026-11-20", "waiting", "2026-11-20"},
		{"a rejection from before the first of them does not count", "list 2", mail.Rejected, "2026-11-10", "waiting", "2026-12-29"},
		{"a row that came from an email already has the real date", "from Gmail", mail.Rejected, "2026-11-20", "waiting", "2026-12-29"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			date, err := time.Parse(time.DateOnly, tt.emailDate)
			if err != nil {
				t.Fatal(err)
			}
			row := Row{"company": "Example", "role": "Developer", "status": "applied", "date_applied": "2026-12-29", "result": "waiting", "note": tt.note}
			log := &Log{Rows: []Row{row}}
			log.Apply([]mail.Update{{Company: "Example", Role: "Developer", Result: tt.result, Email: mail.Email{Date: date}}})
			if row["result"] != tt.wantResult || row["date_applied"] != tt.wantApplied {
				t.Errorf("got %s, applied %s; want %s, applied %s", row["result"], row["date_applied"], tt.wantResult, tt.wantApplied)
			}
		})
	}
}

func TestApply(t *testing.T) {
	on := func(day int, company, role string, result mail.Result) mail.Update {
		return mail.Update{Company: company, Role: role, Result: result, Email: mail.Email{Date: time.Date(2026, 12, day, 12, 0, 0, 0, time.UTC)}}
	}
	applied := func(role, date, result, resultDate string) Row {
		return Row{"company": "Example", "role": role, "status": "applied", "date_applied": date, "result": result, "result_date": resultDate}
	}
	tests := []struct {
		name       string
		rows       []Row
		updates    []mail.Update
		wantResult string
		wantRows   int
	}{
		{"rejection", []Row{applied("Developer", "2026-12-01", "waiting", "")},
			[]mail.Update{on(5, "Example", "Developer", mail.Rejected)}, "rejected", 1},
		{"no role, but only one application there", []Row{applied("Developer", "2026-12-01", "waiting", "")},
			[]mail.Update{on(5, "Example B.V.", "", mail.Rejected)}, "rejected", 1},
		{"no role and two applications: leave it", []Row{applied("Developer", "2026-12-01", "waiting", ""), applied("Tester", "2026-12-01", "waiting", "")},
			[]mail.Update{on(5, "Example", "", mail.Rejected)}, "waiting", 2},
		{"the newest email decides, in any order", []Row{applied("Developer", "2026-12-01", "waiting", "")},
			[]mail.Update{on(9, "Example", "Developer", mail.Rejected), on(5, "Example", "Developer", mail.Interview)}, "rejected", 1},
		{"a rejection from before you applied again", []Row{applied("Developer", "2026-12-20", "waiting", "")},
			[]mail.Update{on(5, "Example", "Developer", mail.Rejected)}, "waiting", 1},
		{"a confirmation does not undo an interview", []Row{applied("Developer", "2026-12-01", "interviewing", "2026-12-04")},
			[]mail.Update{on(5, "Example", "Developer", mail.Waiting)}, "interviewing", 1},
		{"keeps the longer text", []Row{applied("Developer", "2026-12-01", "rejected after interview", "2026-12-04")},
			[]mail.Update{on(5, "Example", "Developer", mail.Rejected)}, "rejected after interview", 1},
		{"unknown application becomes a new row", []Row{applied("Developer", "2026-12-01", "waiting", "")},
			[]mail.Update{on(5, "Example", "Tester", mail.Waiting)}, "waiting", 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			log := &Log{Rows: tt.rows}
			log.Apply(tt.updates)
			if got := log.Rows[0]["result"]; got != tt.wantResult {
				t.Errorf("result = %q, want %q", got, tt.wantResult)
			}
			if len(log.Rows) != tt.wantRows {
				t.Errorf("%d rows, want %d", len(log.Rows), tt.wantRows)
			}
		})
	}
}
