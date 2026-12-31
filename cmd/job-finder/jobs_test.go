package main

import (
	"context"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

// From the website to your applications. While all websites are down, the
// stored jobs must still be there.
func TestFetchThenShowJobs(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	t.Chdir(t.TempDir()) // fetch reads boards.csv here, so give it its own folder
	if err := os.WriteFile(boardsPath, []byte("company,kvk,board,slug\nExample,1,greenhouse,example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	down := false
	client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		if down {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		w.Write([]byte(`{"jobs": [{"title": "Backend Engineer", "location": {"name": "Amsterdam"}, "first_published": "2026-12-05T03:57:35Z"}]}`))
	})}

	if err := showJobs(ctx, pool, 15, true); err == nil || !strings.Contains(err.Error(), "fetch") {
		t.Errorf("without jobs: got %v, want a hint to run fetch", err)
	}
	if err := fetchJobs(ctx, client, pool); err != nil {
		t.Fatal(err)
	}
	down = true
	if err := fetchJobs(ctx, client, pool); err == nil {
		t.Error("nothing could be read, so fetch must say so")
	}
	for range 2 { // the second time there is nothing new
		if err := showJobs(ctx, pool, 15, true); err != nil {
			t.Fatal(err)
		}
	}
	log, err := applog.NewStore(pool).Load(ctx)
	if err != nil || len(log.Applications) != 1 || log.Applications[0].Role != "Backend Engineer" {
		t.Errorf("got %v and %v, want the job once", log.Entries(), err)
	}
}
