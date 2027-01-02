package vacancy

import (
	"testing"
)

func TestFitting(t *testing.T) {
	jobs := []Job{
		{Role: "Backend Engineer", Location: "Amsterdam"},
		{Role: "Backend Engineer", Location: "Berlin"},
		{Role: "Account Manager Software", Location: "Amsterdam"},
		{Role: "Office Assistant", Location: "Amsterdam"},
		{Role: "IT Support Specialist", Location: "Utrecht, Netherlands"},
	}
	got := Fitting(jobs)
	if len(got) != 2 || got[0] != jobs[0] || got[1] != jobs[4] {
		t.Errorf("got %v", got)
	}
}

func TestInNetherlands(t *testing.T) {
	for location, want := range map[string]bool{
		"Rijswijk; Hybrid":     true,
		"'s-Hertogenbosch":     true,
		"Noord-Brabant":        true,
		"Medewerker in Berlin": false,
		"The best office":      false,
		"Hybrid":               false,
	} {
		t.Run(location, func(t *testing.T) {
			if got := InNetherlands(Job{Location: location}); got != want {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}

func TestCouldFit(t *testing.T) {
	for name, tt := range map[string]struct {
		job  Job
		want bool
	}{
		"in the Netherlands": {Job{Role: "Backend Engineer", Location: "Delft"}, true},
		"no place":           {Job{Role: "Backend Engineer"}, true},
		"abroad":             {Job{Role: "Backend Engineer", Location: "Berlin"}, false},
		"another role":       {Job{Role: "Office Assistant"}, false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := CouldFit([]Job{tt.job}); (len(got) == 1) != tt.want {
				t.Errorf("got %v", got)
			}
		})
	}
}
