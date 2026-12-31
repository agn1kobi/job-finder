package main

import (
	"context"
	"net/http"
	"os"
	"testing"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

// Reading the boards takes a minute. What you click on the page in that
// minute must still be in the log after jobs -save.
func TestShowJobsKeepsChangesMadeWhileFetching(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	store := applog.NewStore(pool)
	t.Chdir(t.TempDir()) // the command reads boards.csv here, so give it its own folder
	if err := os.WriteFile(boardsPath, []byte("company,kvk,board,slug\nExample,1,greenhouse,example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	change := func(change func(*applog.Log)) {
		err := store.Update(ctx, func(log *applog.Log) error { change(log); return nil })
		if err != nil {
			t.Error(err)
		}
	}
	change(func(log *applog.Log) {
		log.Applications = []*applog.Application{{Company: "Voorbeeld", Role: "Tester", Status: "to apply"}}
	})
	client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		change(func(log *applog.Log) { log.Applications[0].Status = "applied" }) // a click on the page, during the download
		w.Write([]byte(`{"jobs": [{"title": "Backend Engineer", "location": {"name": "Amsterdam"}, "first_published": "2026-12-05T03:57:35Z"}]}`))
	})}

	if err := showJobs(ctx, client, pool, 15, true); err != nil {
		t.Fatal(err)
	}
	log, err := store.Load(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(log.Applications) != 2 || log.Applications[0].Status != "applied" {
		t.Errorf("got %v, want the change from the page and the new job", log.Entries())
	}
}
