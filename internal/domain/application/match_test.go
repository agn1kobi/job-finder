package application

import (
	"testing"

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
