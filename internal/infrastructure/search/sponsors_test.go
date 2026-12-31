package search

import (
	"context"
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func TestSearchGoesOnWhereItStopped(t *testing.T) {
	ctx := context.Background()
	store := repository.NewCompanies(testdb.New(t))
	if err := store.SaveRegister(ctx, []vacancy.Sponsor{{Name: "Example Bakery", KvK: "1"}, {Name: "Example, Labs", KvK: "2"}}); err != nil {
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

	for _, want := range []repository.Progress{{Checked: 1, Websites: 1}, {Checked: 2, Websites: 1}, {Checked: 2, Websites: 1}} {
		if err := Sponsors(ctx, client, store, 1); err != nil {
			t.Fatal(err)
		}
		if got, err := store.Progress(ctx); err != nil || got != want {
			t.Errorf("got %+v and %v, want %+v", got, err, want)
		}
	}
}
