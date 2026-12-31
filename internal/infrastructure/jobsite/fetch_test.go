package jobsite

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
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
	client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		if strings.Contains(r.URL.Path, "broken") {
			http.Error(w, "down", http.StatusInternalServerError)
			return
		}
		w.Write([]byte(`{"jobs": [{"title": "Backend Engineer", "first_published": "2026-12-05T03:57:35Z"}]}`))
	})}

	results := Sites{client}.FetchAll([]company.Board{
		{Sponsor: vacancy.Sponsor{Name: "Down", KvK: "1"}, Kind: "greenhouse", Slug: "broken"},
		{Sponsor: vacancy.Sponsor{Name: "Up", KvK: "2"}, Kind: "greenhouse", Slug: "fine"},
	})
	if down := results[0]; down.Board.Sponsor.Name != "Down" || down.Err == nil {
		t.Errorf("the broken board = %+v", down)
	}
	if up := results[1]; up.Err != nil || len(up.Jobs) != 1 || up.Jobs[0].Company != "Up" {
		t.Errorf("the good board = %+v", up)
	}
}
