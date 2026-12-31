package applog

import (
	"testing"

	"github.com/agn1kobi/job-finder/internal/mail"
)

func TestFind(t *testing.T) {
	log := &Log{Applications: []*Application{
		{Company: "Voorbeeld", Role: "Python Developer", Status: "applied"},
		{Company: "Voorbeeld", Role: "Platform Engineer (AWS)", Status: "applied"},
		{Company: "Fictief", Role: "Senior Data Engineer", Status: "applied"},
		{Company: "Tweeling", Role: "Backend Engineer Payments", Status: "applied"},
		{Company: "Tweeling", Role: "Backend Engineer Search", Status: "applied"},
		// These two are notes, not applications, so no email is about them.
		{Company: "Voorbeeld", Role: "Embedded Tester", Status: "skip"},
		{Company: "Nieuw", Role: "(company)", Status: "already applied"},
	}}
	tests := []struct {
		name, company, role string
		want                int // position in the log, or -1
		unsure              bool
	}{
		{"same title", "Voorbeeld", "python developer", 0, false},
		{"words around the title", "Voorbeeld", "Python Developer in goede orde ontvangen", 0, false},
		{"a number before the title", "Voorbeeld", "R1234 Platform Engineer AWS", 1, false},
		{"other level", "Fictief", "Data Engineer", -1, true},
		{"fits two applications", "Tweeling", "Backend Engineer", -1, true},
		{"a title that only looks like it", "Voorbeeld", "Python Tester", -1, true},
		{"the same job under another company name", "Moederbedrijf", "R1 Platform Engineer (AWS)", -1, true},
		{"no company", "", "Python Developer", -1, true},
		{"no role and two applications", "Voorbeeld", "", -1, true},
		{"no role and one application", "Fictief", "", 2, false},
		{"another job at a known company", "Voorbeeld", "Embedded Tester", -1, false},
		{"no role, and only a note about the company", "Nieuw", "", -1, true},
		{"a new company", "Nieuw", "Embedded Tester", -1, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			row, unsure := log.find(mail.Update{Company: tt.company, Role: tt.role})
			got := -1
			for i := range log.Applications {
				if row != nil && log.Applications[i].Role == row.Role {
					got = i
				}
			}
			if got != tt.want || unsure != tt.unsure {
				t.Errorf("got row %d, unsure %v; want row %d, unsure %v", got, unsure, tt.want, tt.unsure)
			}
		})
	}
}
