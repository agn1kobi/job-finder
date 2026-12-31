package main

import (
	"net/http"
	"os"
	"testing"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

// Reading the boards takes a minute. What you click on the page in that
// minute must still be in the log after jobs -save.
func TestShowJobsKeepsChangesMadeWhileFetching(t *testing.T) {
	t.Chdir(t.TempDir()) // the command uses fixed paths, so give it its own folder
	if err := os.WriteFile(boardsPath, []byte("company,kvk,board,slug\nExample,1,greenhouse,example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	saveStatus := func(status string) {
		log := &applog.Log{Columns: []string{"company", "role", "status"}, Rows: []applog.Row{{"company": "Voorbeeld", "role": "Tester", "status": status}}}
		if err := log.Save(logPath); err != nil {
			t.Error(err)
		}
	}
	saveStatus("to apply")
	client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		saveStatus("applied") // a click on the page, during the download
		w.Write([]byte(`{"jobs": [{"title": "Backend Engineer", "location": {"name": "Amsterdam"}, "first_published": "2026-12-05T03:57:35Z"}]}`))
	})}

	if err := showJobs(client, 15, true); err != nil {
		t.Fatal(err)
	}
	log, err := applog.Open(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(log.Rows) != 2 || log.Rows[0]["status"] != "applied" {
		t.Errorf("got %v, want the change from the page and the new job", log.Rows)
	}
}
