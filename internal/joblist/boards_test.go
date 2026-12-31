package joblist

import (
	"cmp"
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/testdb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func TestBrokenBoards(t *testing.T) {
	page := board.Board{Sponsor: vacancy.Sponsor{Name: "Alpha", KvK: "1"}, Kind: "page", Slug: "https://alpha.example/jobs"}
	good, empty, down := read(page, "Developer", "Tester"), read(page), failed(page)
	tests := []struct {
		name string
		runs []board.Result
		want string // empty when it is not broken
	}{
		{"has jobs", []board.Result{good, good}, ""},
		{"never had jobs", []board.Result{empty, empty}, ""},
		{"had jobs and now none", []board.Result{good, empty}, "Alpha: 2 before, empty at https://alpha.example/jobs"},
		{"still none the next day", []board.Result{good, empty, empty}, "Alpha: 2 before, empty at https://alpha.example/jobs"},
		{"has jobs again", []board.Result{good, empty, good}, ""},
		{"failed twice", []board.Result{good, down, down}, ""},
		{"keeps failing", []board.Result{good, down, down, down}, "Alpha: 2 before, down at https://alpha.example/jobs"},
		{"never worked", []board.Result{down, down, down}, "Alpha: 0 before, down at https://alpha.example/jobs"},
		{"works again", []board.Result{down, down, down, good}, ""},
		{"failures that are not in a row", []board.Result{down, down, good, down}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store := NewStore(testdb.New(t))
			for _, run := range tt.runs {
				save(t, store, run)
			}
			if got := describe(t, store); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

// describe is what BrokenBoards says, as one line of text.
func describe(t *testing.T, store *Store) string {
	t.Helper()
	broken, err := store.BrokenBoards(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var lines []string
	for _, b := range broken {
		if b.Since.IsZero() {
			t.Errorf("%s has no date", b.Company)
		}
		lines = append(lines, fmt.Sprintf("%s: %d before, %s at %s", b.Company, b.Before, cmp.Or(b.Problem, "empty"), b.Address))
	}
	return strings.Join(lines, "; ")
}

func TestBrokenBoardsWithTheMostJobsFirst(t *testing.T) {
	store := NewStore(testdb.New(t))
	save(t, store, read(alpha, "Developer"), read(beta, "Engineer", "Tester"))
	save(t, store, read(alpha), read(beta))
	if got, want := describe(t, store), "Beta: 2 before, empty at b; Alpha: 1 before, empty at a"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
	save(t, store, read(beta)) // Alpha is no longer followed
	if got, want := describe(t, store), "Beta: 2 before, empty at b"; got != want {
		t.Errorf("got %q, want %q", got, want)
	}
}
