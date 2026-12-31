package applog

import (
	"testing"

	"github.com/agn1kobi/job-finder/internal/mail"
)

func logToSearch() *Log {
	return &Log{Applications: []*Application{
		{Company: "Voorbeeld", Role: "Python Developer", Status: "applied"},
		{Company: "Voorbeeld", Role: "Platform Engineer (AWS)", Status: "applied"},
		{Company: "Fictief", Role: "Senior Data Engineer", Status: "applied"},
		{Company: "Tweeling", Role: "Backend Engineer Payments", Status: "applied"},
		{Company: "Tweeling", Role: "Backend Engineer Search", Status: "applied"},
		{Company: "Voorbeeld", Role: "Embedded Tester", Status: "skip"},
		{Company: "Nieuw", Role: "(company)", Status: "already applied"},
	}}
}

func TestFindsTheApplication(t *testing.T) {
	tests := []struct{ name, company, role, want string }{
		{"same title", "Voorbeeld", "python developer", "Python Developer"},
		{"words around the title", "Voorbeeld", "Python Developer in goede orde ontvangen", "Python Developer"},
		{"a number before the title", "Voorbeeld", "R1234 Platform Engineer AWS", "Platform Engineer (AWS)"},
		{"no role and one application", "Fictief", "", "Senior Data Engineer"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row, _ := logToSearch().find(mail.Update{Company: tt.company, Role: tt.role})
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
		{"no role, and only a note about the company", "Nieuw", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if row, unsure := logToSearch().find(mail.Update{Company: tt.company, Role: tt.role}); row != nil || !unsure {
				t.Errorf("got %+v, unsure %v; want no application, and unsure", row, unsure)
			}
		})
	}
}

func TestSeesANewApplication(t *testing.T) {
	tests := []struct{ name, company, role string }{
		{"another job at a known company", "Voorbeeld", "Embedded Tester"},
		{"a new company", "Nieuw", "Embedded Tester"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if row, unsure := logToSearch().find(mail.Update{Company: tt.company, Role: tt.role}); row != nil || unsure {
				t.Errorf("got %+v, unsure %v; want no application, and sure", row, unsure)
			}
		})
	}
}
