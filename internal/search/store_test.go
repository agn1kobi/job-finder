package search

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/testdb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

var (
	bakery = vacancy.Sponsor{ID: 1, Name: "Example Bakery", KvK: "08013836"}
	labs   = vacancy.Sponsor{ID: 2, Name: "Example, Labs", KvK: "2"}
	gone   = vacancy.Sponsor{Name: "Gone", KvK: "3"}
)

func TestRegisterKeepsWhatWasFound(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testdb.New(t))
	if err := store.SaveRegister(ctx, []vacancy.Sponsor{bakery, labs, bakery, gone}); err != nil {
		t.Fatal(err)
	}
	page := board.Board{Sponsor: labs, Kind: "page", Slug: "https://labs.example/jobs"}
	if err := store.saveFound(ctx, []Found{{Board: page, Website: "https://labs.example", Proof: "name"}}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveRegister(ctx, []vacancy.Sponsor{bakery, labs}); err != nil {
		t.Fatal(err)
	}

	if todo, err := store.unchecked(ctx); err != nil || !slices.Equal(todo, []vacancy.Sponsor{bakery}) {
		t.Errorf("unchecked = %v and %v, want only the bakery", todo, err)
	}
	if boards, err := store.Boards(ctx); err != nil || !slices.Equal(boards, []board.Board{page}) {
		t.Errorf("boards = %v and %v", boards, err)
	}
}

func TestGuessedWebsitesAreOnlyThoseOfJobsToApplyTo(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testdb.New(t))
	_, err := store.pool.Exec(ctx, `
		INSERT INTO companies (name, kvk, website, proof) VALUES ('Guess', '1', 'https://guess.example', 'name'),
			('Sure', '2', 'https://sure.example', 'kvk'), ('No Job', '3', 'https://nojob.example', 'name');
		INSERT INTO applications (company, role, company_id, note) VALUES ('Guess', '', 1, ''), ('Sure', '', 2, '')`)
	if err != nil {
		t.Fatal(err)
	}
	if guessed, err := store.GuessedWebsites(ctx); err != nil || !maps.Equal(guessed, map[int64]string{1: "https://guess.example"}) {
		t.Errorf("got %v and %v", guessed, err)
	}
}

func TestSearchGoesOnWhereItStopped(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testdb.New(t))
	if err := store.SaveRegister(ctx, []vacancy.Sponsor{bakery, labs}); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host != "examplelabs.nl" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		w.Write([]byte("<html><body>Example Labs</body></html>"))
	})}

	for _, want := range []progress{{Checked: 1, Websites: 1}, {Checked: 2, Websites: 1}, {Checked: 2, Websites: 1}} {
		if err := Sponsors(ctx, client, store, 1); err != nil {
			t.Fatal(err)
		}
		if got, err := store.progress(ctx); err != nil || got != want {
			t.Errorf("got %+v and %v, want %+v", got, err, want)
		}
	}
}
