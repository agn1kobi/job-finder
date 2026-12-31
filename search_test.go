package main

import (
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

// fakeWeb answers for every website, from a map of address to page.
type fakeWeb map[string]string

func (web fakeWeb) RoundTrip(r *http.Request) (*http.Response, error) {
	answer := httptest.NewRecorder()
	if page, found := web[r.URL.Host+r.URL.Path]; found {
		answer.WriteString(page)
	} else {
		answer.WriteHeader(http.StatusNotFound)
	}
	response := answer.Result()
	response.Request = r
	return response, nil
}

func TestCheckSponsor(t *testing.T) {
	sponsor := Sponsor{"Voorbeeld Labs B.V.", "08013836"}
	tests := []struct {
		name  string
		web   fakeWeb
		want  Board
		proof string
	}{
		{"own page, through two links", fakeWeb{
			"voorbeeldlabs.nl":           `Voorbeeld Labs <a href="/werken">Werken bij ons</a>`,
			"voorbeeldlabs.nl/werken":    `<a href="/vacatures">Alle vacatures</a>`,
			"voorbeeldlabs.nl/vacatures": `<a href="/vacatures/1">Backend Developer</a> KvK 08013836`,
		}, Board{sponsor, "page", "https://voorbeeldlabs.nl/vacatures"}, "kvk"},
		{"a job site wins", fakeWeb{
			"voorbeeldlabs.com":                   `Voorbeeld Labs <a href="/careers">Careers</a>`,
			"voorbeeldlabs.com/careers":           `<a href="https://voorbeeld.recruitee.com/">Jobs</a> <a href="/x">Backend Developer</a>`,
			"voorbeeld.recruitee.com/api/offers/": `{"offers": [{"title": "Tester", "published_at": "2026-12-18 10:00:00 UTC"}]}`,
		}, Board{sponsor, "recruitee", "voorbeeld"}, "name"},
		{"separate careers website", fakeWeb{
			"voorbeeldlabs.nl":          `Voorbeeld Labs`,
			"werkenbijvoorbeeldlabs.nl": `<a href="/1">PLC Engineer</a>`,
		}, Board{sponsor, "page", "https://werkenbijvoorbeeldlabs.nl"}, "name"},
		{"address for sale", fakeWeb{"voorbeeldlabs.nl": `voorbeeldlabs.nl: this domain is for sale`}, Board{Sponsor: sponsor}, ""},
		{"website of someone else", fakeWeb{"voorbeeldlabs.nl": `Bakery Jansen <a href="/jobs">Jobs</a>`}, Board{Sponsor: sponsor}, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := checkSponsor(&http.Client{Transport: tt.web}, sponsor)
			if got.Board != tt.want || got.Proof != tt.proof {
				t.Errorf("\n got %+v\nwant %+v with proof %q", got, tt.want, tt.proof)
			}
		})
	}
}

func TestSiteNames(t *testing.T) {
	want := []string{"examplelabseurope", "example-labs-europe", "examplelabs", "example-labs"}
	if got := siteNames("Example Labs (NL) Europe B.V."); !slices.Equal(got, want) {
		t.Errorf("got %v, want %v", got, want)
	}
}

func pageAt(t *testing.T, address, html string) *Page {
	t.Helper()
	parsed, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	page, err := getPage(&http.Client{Transport: fakeWeb{parsed.Host + parsed.Path: html}}, address)
	if err != nil {
		t.Fatal(err)
	}
	return page
}

func TestJobsOnPage(t *testing.T) {
	tests := []struct {
		name, address, html string
		want                string // role @ place, or nothing
	}{
		{"plain link", "https://example.nl/jobs", `<a href="1">Backend Developer</a>`, "Backend Developer @ Netherlands"},
		{"card with heading", "https://example.com/jobs", `<a href="1"><h3>Data Engineer</h3><p>Utrecht</p></a>`, "Data Engineer @ Utrecht"},
		{"read more below a heading", "https://example.com/jobs", `<li><h3>PLC Engineer</h3>Delft <a href="1">Read more</a></li>`, "PLC Engineer @ Delft"},
		{"animated title", "https://example.nl/jobs", `<a href="1"><i>Web Developer</i><i>Web Developer</i></a>`, "Web Developer @ Netherlands"},
		{"same job twice", "https://example.nl/jobs", `<a href="1">Web Developer</a><a href="2">Web Developer</a>`, "Web Developer @ Netherlands"},
		{"abroad", "https://example.com/jobs", `<li><a href="1">Backend Developer</a> Berlin</li>`, "Backend Developer @ "},
		{"service pages", "https://example.nl/jobs", `<a href="1">Software</a><a href="2">DevOps</a><a href="3">For developers</a>`, ""},
		{"not technical", "https://example.nl/jobs", `<a href="1">HR Specialist</a><a href="2">CNC Programmer</a>`, ""},
		{"archived", "https://example.nl/jobs", `<li>Gearchiveerd <a href="1">Web Developer</a></li>`, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var got []string
			for _, job := range jobsOnPage(pageAt(t, tt.address, tt.html), Sponsor{"Example", "1"}) {
				got = append(got, job.Role+" @ "+job.Location)
			}
			if strings.Join(got, "; ") != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFoundFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "companies.csv")
	found := []Found{
		{Board{Sponsor{"Example, Labs", "08013836"}, "page", "https://example.com/jobs"}, "https://example.com", "name", "2026-12-30"},
		{Board{Sponsor{"Nothing", "1"}, "", ""}, "", "", "2026-12-30"},
	}
	if err := saveFound(path, found); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadFound(path); err != nil || !slices.Equal(got, found) {
		t.Errorf("got %v and %v", got, err)
	}
	chosen := []Board{{Sponsor{"Chosen", "2"}, "lever", "chosen"}}
	boards, err := allBoards(chosen, path)
	if err != nil || len(boards) != 2 || boards[1] != found[0].Board {
		t.Errorf("boards = %v and %v", boards, err)
	}
}

func TestPickMixedLeavesRoomForJobsWithoutDate(t *testing.T) {
	var jobs []Job
	for _, name := range []string{"A", "B", "C", "D"} {
		jobs = append(jobs, Job{Company: "Dated" + name, Role: "Developer", PostedOn: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)})
		jobs = append(jobs, Job{Company: "Undated" + name, Role: "Developer"})
	}
	count := func(picked []Job) (undated int) {
		for _, job := range picked {
			if job.PostedOn.IsZero() {
				undated++
			}
		}
		return undated
	}
	if got := PickMixed(jobs, nil, 3); len(got) != 3 || count(got) != 1 {
		t.Errorf("limit 3: %v", got)
	}
	if got := PickMixed(jobs, nil, 7); len(got) != 7 || count(got) != 3 {
		t.Errorf("limit 7: %v", got)
	}
	if got := PickMixed(jobs, nil, 100); len(got) != 8 {
		t.Errorf("limit 100: %v", got)
	}
}
