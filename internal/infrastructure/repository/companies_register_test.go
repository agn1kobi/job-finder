package repository

import (
	"context"
	"maps"
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

var (
	bakery = vacancy.Sponsor{Name: "Example Bakery", KvK: "08013836"}
	labs   = vacancy.Sponsor{Name: "Example, Labs", KvK: "2"}
	gone   = vacancy.Sponsor{Name: "Gone", KvK: "3"}
)

// storeWithLabsFound has the bakery, not searched yet, and the labs with their jobs page.
func storeWithLabsFound(t *testing.T) (*Companies, company.Board) {
	t.Helper()
	store := NewCompanies(testdb.New(t))
	saveRegister(t, store, bakery, labs, bakery, gone)
	todo, err := store.Searched(context.Background())
	if err != nil || len(todo) != 3 {
		t.Fatalf("got %v and %v, want every company once", todo, err)
	}
	page := company.Board{Sponsor: todo[1].Sponsor, Kind: "page", Slug: "https://labs.example/jobs"}
	if err := store.SaveFound(context.Background(), []company.Found{{Board: page, Website: "https://labs.example", Proof: "name"}}); err != nil {
		t.Fatal(err)
	}
	return store, page
}

func saveRegister(t *testing.T, store *Companies, sponsors ...vacancy.Sponsor) {
	t.Helper()
	if err := store.SaveRegister(context.Background(), sponsors); err != nil {
		t.Fatal(err)
	}
}

func TestANewRegisterKeepsTheJobsPages(t *testing.T) {
	store, page := storeWithLabsFound(t)
	saveRegister(t, store, bakery, labs)
	if boards, err := store.BoardsReadBefore(context.Background(), time.Now()); err != nil || !slices.Equal(boards, []company.Board{page}) {
		t.Errorf("boards = %v and %v", boards, err)
	}
}

func TestACompanyThatLeftTheRegisterIsNotSearched(t *testing.T) {
	store, _ := storeWithLabsFound(t)
	saveRegister(t, store, bakery, labs)
	if todo, err := store.Searched(context.Background()); err != nil || len(todo) != 2 {
		t.Errorf("got %v and %v, want the bakery and the labs", todo, err)
	}
}

func TestGuessedWebsitesAreOnlyThoseOfJobsToApplyTo(t *testing.T) {
	ctx := context.Background()
	store := NewCompanies(testdb.New(t))
	_, err := store.pool.Exec(ctx, `
		INSERT INTO companies (id, name, kvk, website, proof) VALUES ($1, 'Guess', '', 'https://guess.example', 'name'),
			($2, 'Sure', '', 'https://sure.example', 'kvk'), ($3, 'No Job', '', 'https://nojob.example', 'name')`,
		testdb.ID(1), testdb.ID(2), testdb.ID(3))
	if err != nil {
		t.Fatal(err)
	}
	_, err = store.pool.Exec(ctx, "INSERT INTO applications (role, company_id, note) VALUES ('', $1, ''), ('', $2, '')",
		testdb.ID(1), testdb.ID(2))
	if err != nil {
		t.Fatal(err)
	}
	if guessed, err := store.GuessedWebsites(ctx); err != nil || !maps.Equal(guessed, map[string]string{testdb.ID(1): "https://guess.example"}) {
		t.Errorf("got %v and %v", guessed, err)
	}
}

func TestSearchedTellsWhatIsKnown(t *testing.T) {
	store, page := storeWithLabsFound(t)
	_, err := store.pool.Exec(context.Background(), "INSERT INTO jobs (company_id, role, url, location) VALUES ($1, 'Chef', 'https://labs.example/1', '')", page.Sponsor.ID)
	if err != nil {
		t.Fatal(err)
	}
	all, err := store.Searched(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	got := all[1]
	if got.Board != page || got.Website != "https://labs.example" || got.Proof != "name" || got.On == nil || !got.HadJobs {
		t.Errorf("got %+v", got)
	}
}
