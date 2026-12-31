package applog

import (
	"testing"

	"github.com/agn1kobi/job-finder/internal/mail"
)

func TestFind(t *testing.T) {
	log := &Log{Rows: []Row{
		{"company": "Voorbeeld", "role": "Python Developer", "status": "applied"},
		{"company": "Voorbeeld", "role": "Platform Engineer (AWS)", "status": "applied"},
		{"company": "Fictief", "role": "Senior Data Engineer", "status": "applied"},
		{"company": "Tweeling", "role": "Backend Engineer Payments", "status": "applied"},
		{"company": "Tweeling", "role": "Backend Engineer Search", "status": "applied"},
		// These two are notes, not applications, so no email is about them.
		{"company": "Voorbeeld", "role": "Embedded Tester", "status": "skip"},
		{"company": "Nieuw", "role": "(company)", "status": "already applied"},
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
			for i := range log.Rows {
				if row != nil && log.Rows[i]["role"] == row["role"] {
					got = i
				}
			}
			if got != tt.want || unsure != tt.unsure {
				t.Errorf("got row %d, unsure %v; want row %d, unsure %v", got, unsure, tt.want, tt.unsure)
			}
		})
	}
}
