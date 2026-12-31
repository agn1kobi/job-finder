package application

import (
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

func TestIsSeen(t *testing.T) {
	log := []Entry{
		{Company: "Example", Role: "Junior Software Engineer"},
		{Company: "Unknown Role"},
	}
	tests := []struct {
		name, company, role string
		want                bool
	}{
		{"same company and role", "Example", "Junior Software Engineer", true},
		{"other case and outer spaces", " EXAMPLE", "junior software engineer ", true},
		{"new role at a known company", "Example", "Backend Developer", false},
		{"an unknown role does not block the company", "Unknown Role", "Python Developer", false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := IsSeen(vacancy.Job{Company: tt.company, Role: tt.role}, log); got != tt.want {
				t.Errorf("IsSeen(%q, %q) = %v, want %v", tt.company, tt.role, got, tt.want)
			}
		})
	}
}

func TestEntriesFindTheLinkInTheNote(t *testing.T) {
	log := &Log{Applications: []*Application{{Company: "Example", Note: "list 1; https://example.com/1"}}}
	if got := log.Entries()[0].Link; got != "https://example.com/1" {
		t.Errorf("got %q", got)
	}
}
