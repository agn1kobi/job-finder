package vacancy

import (
	"errors"
	"testing"
)

func TestOfType(t *testing.T) {
	jobs := []Job{{Role: "Backend Developer"}, {Role: "Data Engineer"}, {Role: "PLC Engineer"}}
	for name, want := range map[string]string{"software": "Backend Developer", "data": "Data Engineer", "automation": "PLC Engineer"} {
		t.Run(name, func(t *testing.T) {
			if got := OfType(jobs, name); len(got) != 1 || got[0].Role != want {
				t.Errorf("got %+v, want %q", got, want)
			}
		})
	}
}

func TestNoTypeIsAllJobs(t *testing.T) {
	if got := OfType([]Job{{Role: "Backend Developer"}, {Role: "Data Engineer"}}, ""); len(got) != 2 {
		t.Errorf("got %+v", got)
	}
}

func TestCheckType(t *testing.T) {
	for name, want := range map[string]error{"": nil, "data": nil, "cook": ErrUnknownType} {
		t.Run("type "+name, func(t *testing.T) {
			if got := CheckType(name); !errors.Is(got, want) {
				t.Errorf("got %v, want %v", got, want)
			}
		})
	}
}
