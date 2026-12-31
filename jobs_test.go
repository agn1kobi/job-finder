package main

import (
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"
)

func TestFitting(t *testing.T) {
	jobs := []Job{
		{Role: "Backend Engineer", Location: "Amsterdam"},
		{Role: "Backend Engineer", Location: "Berlin"},
		{Role: "Account Manager Software", Location: "Amsterdam"},
		{Role: "Office Assistant", Location: "Amsterdam"},
		{Role: "IT Support Specialist", Location: "Utrecht, Netherlands"},
	}
	got := Fitting(jobs)
	if len(got) != 2 || got[0] != jobs[0] || got[1] != jobs[4] {
		t.Errorf("got %v", got)
	}
}

func TestAshbyAndLever(t *testing.T) {
	sponsor := Sponsor{"Example B.V.", "08013836"}
	want := Job{"Example B.V.", "08013836", "Backend Engineer", "https://example.com/1", "Berlin; Amsterdam",
		time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)}

	got, err := ParseAshby(strings.NewReader(`{"jobs": [{"title": "Backend Engineer", "jobUrl": "https://example.com/1",
		"location": "Berlin", "secondaryLocations": [{"location": "Amsterdam"}], "publishedAt": "2026-12-08T10:23:54.326+00:00"}]}`), sponsor)
	if err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("Ashby: got %v and %v, want %v", got, err, want)
	}

	want.Location = "Amsterdam"
	got, err = ParseLever(strings.NewReader(`[{"text": "Backend Engineer", "hostedUrl": "https://example.com/1",
		"categories": {"location": "Amsterdam"}, "createdAt": 1796725434000}]`), sponsor)
	if err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("Lever: got %v and %v, want %v", got, err, want)
	}
}

func TestOneBrokenBoardDoesNotStopTheRest(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/broken" {
			http.Error(w, "down", http.StatusInternalServerError)
			return
		}
		w.Write([]byte(`{"jobs": [{"title": "Backend Engineer", "first_published": "2026-12-05T03:57:35Z"}]}`))
	}))
	defer server.Close()
	boardKinds["test"] = boardKind{server.URL + "/%s", ParseGreenhouse}
	defer delete(boardKinds, "test")

	jobs, errs := FetchBoards(server.Client(), []Board{
		{Sponsor{"Down", "1"}, "test", "broken"},
		{Sponsor{"Up", "2"}, "test", "fine"},
	})
	if len(jobs) != 1 || jobs[0].Company != "Up" {
		t.Errorf("jobs = %v", jobs)
	}
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "Down") {
		t.Errorf("errs = %v", errs)
	}
}

func TestBoardsFileIsValid(t *testing.T) {
	if _, err := ReadBoards("boards.csv"); err != nil {
		t.Error(err)
	}
}

// Reading the boards takes a minute. What you click on the page in that
// minute must still be in the log after jobs -save.
func TestShowJobsKeepsChangesMadeWhileFetching(t *testing.T) {
	t.Chdir(t.TempDir()) // the command uses fixed paths, so give it its own folder
	if err := os.WriteFile(boardsPath, []byte("company,kvk,board,slug\nExample,1,test,example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
	before := &LogFile{Columns: logColumns, Rows: []Row{{"company": "Voorbeeld", "role": "Tester", "status": "to apply"}}}
	if err := before.Save(logPath); err != nil {
		t.Fatal(err)
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		during := &LogFile{Columns: logColumns, Rows: []Row{{"company": "Voorbeeld", "role": "Tester", "status": "applied"}}}
		if err := during.Save(logPath); err != nil {
			t.Error(err)
		}
		w.Write([]byte(`{"jobs": [{"title": "Backend Engineer", "location": {"name": "Amsterdam"}, "first_published": "2026-12-05T03:57:35Z"}]}`))
	}))
	defer server.Close()
	boardKinds["test"] = boardKind{server.URL + "/%s", ParseGreenhouse}
	defer delete(boardKinds, "test")

	if err := showJobs(server.Client(), 15, true); err != nil {
		t.Fatal(err)
	}
	log, err := OpenLog(logPath)
	if err != nil {
		t.Fatal(err)
	}
	if len(log.Rows) != 2 || log.Rows[0]["status"] != "applied" {
		t.Errorf("got %v, want the change from the page and the new job", log.Rows)
	}
}
