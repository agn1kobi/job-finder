package applog

import (
	"testing"

	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func TestIsSeen(t *testing.T) {
	log := []Entry{
		{"Demcon", "Junior Software Engineer", "applied"},
		{"Portbase", "", "skip"},
		{"Closed Company", "", "exclude"},
		{"Finished Company", "(company)", "already applied"},
	}
	tests := []struct {
		name, company, role string
		want                bool
	}{
		{"same company and role", "Demcon", "Junior Software Engineer", true},
		{"other case and outer spaces", " DEMCON", "junior software engineer ", true},
		{"new role at a known company", "Demcon", "Backend Developer", false},
		{"skip row does not block the company", "Portbase", "Python Developer", false},
		{"excluded company", "Closed Company", "Backend Developer", true},
		{"company already applied to", "Finished Company", "Backend Developer", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsSeen(vacancy.Job{Company: tt.company, Role: tt.role}, log); got != tt.want {
				t.Errorf("IsSeen(%q, %q) = %v, want %v", tt.company, tt.role, got, tt.want)
			}
		})
	}
}
