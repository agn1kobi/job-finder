package jobsite

import (
	"errors"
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

func TestWorkdayIsNotAsked(t *testing.T) {
	web := fakeweb.Func(func(http.ResponseWriter, *http.Request) { t.Error("asked Workday") })
	board := company.Board{Kind: "workday", Slug: "example.wd3.myworkdayjobs.com/Careers"}
	if _, err := Fetch(&http.Client{Transport: web}, board); !errors.Is(err, company.ErrOnlyPeople) {
		t.Errorf("got %v", err)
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

func TestBambooHR(t *testing.T) {
	web := fakeweb.Sites{"example.bamboohr.com/careers/list": `{"result": [{"id": "7", "jobOpeningName": "Backend Engineer",
		"location": {"city": "Delft", "state": null}, "atsLocation": {"city": null, "country": "Netherlands"}}]}`}
	got, err := Fetch(&http.Client{Transport: web}, company.Board{Kind: "bamboohr", Slug: "example"})
	want := vacancy.Job{Role: "Backend Engineer", URL: "https://example.bamboohr.com/careers/7", Location: "Delft, Netherlands"}
	if err != nil || len(got) != 1 || got[0] != want {
		t.Errorf("\n got %v and %v\nwant %v", got, err, want)
	}
}

func TestHiBobGetsTheNameOfTheCompany(t *testing.T) {
	var got string
	web := fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		got = r.Header.Get("companyIdentifier")
		w.Write([]byte(`{}`))
	})
	if _, err := Fetch(&http.Client{Transport: web}, company.Board{Kind: "hibob", Slug: "example"}); err != nil || got != "example" {
		t.Errorf("got %q and %v", got, err)
	}
}
