package search

import (
	"context"
	"io"
	"net/http"
	"slices"
	"testing"

	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/testdb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

var (
	bakery = vacancy.Sponsor{Name: "Example Bakery", KvK: "08013836"}
	labs   = vacancy.Sponsor{Name: "Example, Labs", KvK: "2"}
	chosen = vacancy.Sponsor{Name: "Chosen", KvK: "3"}
)

func TestRegisterKeepsWhatWasFound(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testdb.New(t))
	// The real register has some companies twice.
	if err := store.SaveRegister(ctx, []vacancy.Sponsor{bakery, labs, bakery, chosen}); err != nil {
		t.Fatal(err)
	}
	page := board.Board{Sponsor: labs, Kind: "page", Slug: "https://labs.example/jobs"}
	if err := store.saveFound(ctx, []Found{{Board: page, Website: "https://labs.example", Proof: "name"}}); err != nil {
		t.Fatal(err)
	}
	if err := store.SaveRegister(ctx, []vacancy.Sponsor{bakery, labs}); err != nil { // Chosen has left
		t.Fatal(err)
	}

	if todo, err := store.unchecked(ctx); err != nil || !slices.Equal(todo, []vacancy.Sponsor{bakery}) {
		t.Errorf("unchecked = %v and %v, want only the bakery", todo, err)
	}
	if boards, err := store.Boards(ctx); err != nil || !slices.Equal(boards, []board.Board{page}) {
		t.Errorf("boards = %v and %v", boards, err)
	}
	if guessed, err := store.GuessedWebsites(ctx); err != nil || len(guessed) != 1 || guessed["2"] != "https://labs.example" {
		t.Errorf("guessed = %v and %v", guessed, err)
	}
}

func TestSearchGoesOnWhereItStopped(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testdb.New(t))
	if err := store.SaveRegister(ctx, []vacancy.Sponsor{bakery, chosen, labs}); err != nil {
		t.Fatal(err)
	}
	client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host != "examplelabs.nl" {
			w.WriteHeader(http.StatusNotFound)
			return
		}
		w.Header().Set("Content-Type", "text/html")
		io.WriteString(w, "<html><body>Example Labs</body></html>")
	})}
	boards := []board.Board{{Sponsor: chosen, Kind: "lever", Slug: "chosen"}}

	// The labs go first, because they have a technical name.
	for _, want := range []progress{{Checked: 1, Websites: 1}, {Checked: 2, Websites: 1}, {Checked: 2, Websites: 1}} {
		if err := Sponsors(ctx, client, store, boards, 1); err != nil {
			t.Fatal(err)
		}
		if got, err := store.progress(ctx); err != nil || got != want {
			t.Errorf("got %+v and %v, want %+v", got, err, want)
		}
	}
}
