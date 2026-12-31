package search

import (
	"context"
	"maps"
	"net/http"
	"slices"
	"testing"

	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

var (
	bakery = vacancy.Sponsor{Name: "Example Bakery", KvK: "08013836"}
	labs   = vacancy.Sponsor{Name: "Example, Labs", KvK: "2"}
	gone   = vacancy.Sponsor{Name: "Gone", KvK: "3"}
)

// storeWithLabsFound has the bakery, not searched yet, and the labs with their jobs page.
func storeWithLabsFound(t *testing.T) (*Store, board.Board) {
	t.Helper()
	store := NewStore(testdb.New(t))
	saveRegister(t, store, bakery, labs, bakery, gone)
	todo, err := store.unchecked(context.Background())
	if err != nil || len(todo) != 3 {
		t.Fatalf("got %v and %v, want every company once", todo, err)
	}
	page := board.Board{Sponsor: todo[1], Kind: "page", Slug: "https://labs.example/jobs"}
	if err := store.saveFound(context.Background(), []Found{{Board: page, Website: "https://labs.example", Proof: "name"}}); err != nil {
		t.Fatal(err)
	}
	return store, page
}

func saveRegister(t *testing.T, store *Store, sponsors ...vacancy.Sponsor) {
	t.Helper()
	if err := store.SaveRegister(context.Background(), sponsors); err != nil {
		t.Fatal(err)
	}
}

func TestANewRegisterKeepsTheJobsPages(t *testing.T) {
	store, page := storeWithLabsFound(t)
	saveRegister(t, store, bakery, labs)
	if boards, err := store.Boards(context.Background()); err != nil || !slices.Equal(boards, []board.Board{page}) {
		t.Errorf("boards = %v and %v", boards, err)
	}
}

func TestACompanyThatLeftTheRegisterIsNotSearched(t *testing.T) {
	store, _ := storeWithLabsFound(t)
	saveRegister(t, store, bakery, labs)
	if todo, err := store.unchecked(context.Background()); err != nil || len(todo) != 1 || todo[0].Name != bakery.Name {
		t.Errorf("unchecked = %v and %v, want only the bakery", todo, err)
	}
}

func TestGuessedWebsitesAreOnlyThoseOfJobsToApplyTo(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testdb.New(t))
	_, err := store.pool.Exec(ctx, `
		INSERT INTO companies (id, name, kvk, website, proof) VALUES ($1, 'Guess', '', 'https://guess.example', 'name'),
			($2, 'Sure', '', 'https://sure.example', 'kvk'), ($3, 'No Job', '', 'https://nojob.example', 'name')`,
		testdb.ID(1), testdb.ID(2), testdb.ID(3))
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.pool.Exec(ctx, "INSERT INTO applications (company, role, company_id, note) VALUES ('Guess', '', $1, ''), ('Sure', '', $2, '')",
		testdb.ID(1), testdb.ID(2))
	if err != nil {
		t.Fatal(err)
	}
	if guessed, err := store.GuessedWebsites(ctx); err != nil || !maps.Equal(guessed, map[string]string{testdb.ID(1): "https://guess.example"}) {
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
