package repository

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/company"
)

func TestBrokenBoards(t *testing.T) {
	good, empty, down := read(alpha, "Developer", "Tester"), read(alpha), failed(alpha)
	tests := []struct {
		name string
		runs []company.Fetched
		want string
	}{
		{"has jobs", []company.Fetched{good, good}, ""},
		{"never had jobs", []company.Fetched{empty, empty}, ""},
		{"had jobs and now none", []company.Fetched{good, empty}, "Alpha: 2 before, empty at https://alpha.example/jobs"},
		{"still none the next day", []company.Fetched{good, empty, empty}, "Alpha: 2 before, empty at https://alpha.example/jobs"},
		{"has jobs again", []company.Fetched{good, empty, good}, ""},
		{"failed twice", []company.Fetched{good, down, down}, ""},
		{"keeps failing", []company.Fetched{good, down, down, down}, "Alpha: 2 before, down at https://alpha.example/jobs"},
		{"never worked", []company.Fetched{down, down, down}, "Alpha: 0 before, down at https://alpha.example/jobs"},
		{"works again", []company.Fetched{down, down, down, good}, ""},
		{"failures that are not in a row", []company.Fetched{down, down, good, down}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, _ := newJobs(t)
			for _, run := range tt.runs {
				saveJobs(t, store, run)
			}
			if got := describe(t, store); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestABoardThatRefusesIsRemembered(t *testing.T) {
	store, _ := newJobs(t)
	refused := failed(alpha)
	refused.Err = errors.New("https://alpha.example/jobs: 403 Forbidden")
	saveJobs(t, store, refused)
	if got := namesOf(t, NewCompanies(store.pool), company.Refused, "", 0, 9); !slices.Equal(got, []string{"Alpha"}) {
		t.Errorf("got %q", got)
	}
}

func describe(t *testing.T, jobs *Jobs) string {
	t.Helper()
	broken, err := NewCompanies(jobs.pool).List(context.Background(), company.Broken, "", 0, 50)
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, b := range broken {
		if b.Read.Since() == nil {
			t.Errorf("%s has no date", b.Sponsor.Name)
		}
		lines = append(lines, fmt.Sprintf("%s: %d before, %s at %s", b.Sponsor.Name, b.Read.Jobs, cmp.Or(b.Read.Problem, "empty"), b.Address()))
	}
	return strings.Join(lines, "; ")
}

func TestBrokenBoardsWithTheMostJobsFirst(t *testing.T) {
	store, pool := newJobs(t)
	saveJobs(t, store, read(alpha, "Developer"), read(beta, "Engineer", "Tester"))
	saveJobs(t, store, read(alpha), read(beta))
	if got, want := describe(t, store), "Beta: 2 before, empty at https://beta.example/jobs; Alpha: 1 before, empty at https://alpha.example/jobs"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	loseJobsPage(t, pool, alpha)
	saveJobs(t, store, read(beta))
	if got, want := describe(t, store), "Beta: 2 before, empty at https://beta.example/jobs"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
