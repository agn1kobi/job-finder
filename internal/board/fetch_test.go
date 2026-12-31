package board

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func TestAshbyAndLever(t *testing.T) {
	sponsor := vacancy.Sponsor{Name: "Example B.V.", KvK: "08013836"}
	want := vacancy.Job{Company: "Example B.V.", KvK: "08013836", Role: "Backend Engineer", URL: "https://example.com/1", Location: "Berlin; Amsterdam",
		PostedOn: time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)}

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

	jobs, errs := FetchAll(server.Client(), []Board{
		{vacancy.Sponsor{Name: "Down", KvK: "1"}, "test", "broken"},
		{vacancy.Sponsor{Name: "Up", KvK: "2"}, "test", "fine"},
	})
	if len(jobs) != 1 || jobs[0].Company != "Up" {
		t.Errorf("jobs = %v", jobs)
	}
	if len(errs) != 1 || !strings.Contains(errs[0].Error(), "Down") {
		t.Errorf("errs = %v", errs)
	}
}

func TestBoardsFileIsValid(t *testing.T) {
	if _, err := ReadList("../../boards.csv"); err != nil {
		t.Error(err)
	}
}
