package application

import (
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func logToSearch() *Log {
	return &Log{Applications: []*Application{
		{Company: "Voorbeeld", Role: "Python Developer", Stage: Applied},
		{Company: "Voorbeeld", Role: "Platform Engineer (AWS)", Stage: Applied},
		{Company: "Fictief", Role: "Senior Data Engineer", Stage: Applied},
		{Company: "Tweeling", Role: "Backend Engineer Payments", Stage: Applied},
		{Company: "Tweeling", Role: "Backend Engineer Search", Stage: Applied},
		{Company: "Voorbeeld", Role: "Embedded Tester", Stage: Skipped},
		{Company: "Nieuw", Role: "", Stage: Applied},
	}}
}

func TestFindsTheApplication(t *testing.T) {
	tests := []struct{ name, company, role, want string }{
		{"same title", "Voorbeeld", "python developer", "Python Developer"},
		{"words around the title", "Voorbeeld", "Python Developer in goede orde ontvangen", "Python Developer"},
		{"a number before the title", "Voorbeeld", "R1234 Platform Engineer AWS", "Platform Engineer (AWS)"},
		{"no role and one application", "Fictief", "", "Senior Data Engineer"},
		{"you applied without writing down the role", "Nieuw", "Embedded Tester", ""},
		{"no role in the email and in the application", "Nieuw", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row, _ := logToSearch().ApplicationOf(mail.Update{Company: tt.company, Role: tt.role})
			if row == nil || row.Role != tt.want {
				t.Errorf("got %+v, want %s", row, tt.want)
			}
		})
	}
}

func TestDoesNotGuess(t *testing.T) {
	tests := []struct{ name, company, role string }{
		{"other level", "Fictief", "Data Engineer"},
		{"fits two applications", "Tweeling", "Backend Engineer"},
		{"a title that only looks like it", "Voorbeeld", "Python Tester"},
		{"the same job under another company name", "Moederbedrijf", "R1 Platform Engineer (AWS)"},
		{"no company", "", "Python Developer"},
		{"no role and two applications", "Voorbeeld", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if row, unsure := logToSearch().ApplicationOf(mail.Update{Company: tt.company, Role: tt.role}); row != nil || !unsure {
				t.Errorf("got %+v, unsure %v; want no application, and unsure", row, unsure)
			}
		})
	}
}

func TestSeesANewApplication(t *testing.T) {
	tests := []struct{ name, company, role string }{
		{"another job at a known company", "Voorbeeld", "Embedded Tester"},
		{"a new company", "Onbekend", "Embedded Tester"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if row, unsure := logToSearch().ApplicationOf(mail.Update{Company: tt.company, Role: tt.role}); row != nil || unsure {
				t.Errorf("got %+v, unsure %v; want no application, and sure", row, unsure)
			}
		})
	}
}

func emailOn(day int, result mail.Result) mail.Update {
	return mail.Update{Company: "Example", Role: "Tester", Result: result, Email: mail.Email{Date: time.Date(2026, 12, day, 9, 0, 0, 0, time.UTC)}}
}

func TestAnEmailAboutAlmostTheSameTitleAsAnApplicationThatIsOver(t *testing.T) {
	for _, tt := range []struct {
		name       string
		stage      Stage
		stageAt    string
		update     mail.Update
		wantUnsure bool
	}{
		{"a confirmation after the rejection is a new application", Rejected, "2026-12-08T00:00:00Z", emailOn(20, mail.Waiting), false},
		{"also when it was closed", Closed, "2026-12-08T00:00:00Z", emailOn(20, mail.Waiting), false},
		{"a confirmation from before the rejection", Rejected, "2026-12-08T00:00:00Z", emailOn(2, mail.Waiting), true},
		{"a rejection that nobody knows the date of", Rejected, "", emailOn(20, mail.Waiting), true},
		{"another rejection", Rejected, "2026-12-08T00:00:00Z", emailOn(20, mail.Rejected), true},
		{"an application that still runs", Applied, "2026-12-08T00:00:00Z", emailOn(20, mail.Waiting), true},
	} {
		t.Run(tt.name, func(t *testing.T) {
			log := &Log{Applications: []*Application{{Company: "Example", Role: "Medior Tester", Stage: tt.stage, StageAt: tt.stageAt}}}
			if row, unsure := log.ApplicationOf(tt.update); row != nil || unsure != tt.wantUnsure {
				t.Errorf("got %+v, unsure %v, want unsure %v", row, unsure, tt.wantUnsure)
			}
		})
	}
}

func TestAppliedAgainAlsoWithTheSameTitleAtAnotherCompany(t *testing.T) {
	log := &Log{Applications: []*Application{
		{Company: "Example", Role: "Medior Tester", Stage: Rejected, StageAt: "2026-12-08T00:00:00Z"},
		{Company: "Other", Role: "Tester", Stage: Applied},
	}}
	if row, unsure := log.ApplicationOf(emailOn(20, mail.Waiting)); row != nil || unsure {
		t.Errorf("got %+v, unsure %v, want a new application", row, unsure)
	}
}
