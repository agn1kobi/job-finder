package search

import (
	"net/http"
	"slices"
	"sync"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func TestCheckSponsor(t *testing.T) {
	sponsor := vacancy.Sponsor{Name: "Voorbeeld Labs B.V.", KvK: "08013836"}
	tests := []struct {
		name  string
		web   fakeweb.Sites
		want  company.Board
		proof string
	}{
		{"own page, through two links", fakeweb.Sites{
			"voorbeeldlabs.nl":           `Voorbeeld Labs <a href="/werken">Werken bij ons</a>`,
			"voorbeeldlabs.nl/werken":    `<a href="/vacatures">Alle vacatures</a>`,
			"voorbeeldlabs.nl/vacatures": `<a href="/vacatures/1">Backend Developer</a> KvK 08013836`,
		}, company.Board{Sponsor: sponsor, Kind: "page", Slug: "https://voorbeeldlabs.nl/vacatures"}, "kvk"},
		{"a job site wins", fakeweb.Sites{
			"voorbeeldlabs.com":                   `Voorbeeld Labs <a href="/careers">Careers</a>`,
			"voorbeeldlabs.com/careers":           `<a href="https://voorbeeld.recruitee.com/">Jobs</a> <a href="/x">Backend Developer</a>`,
			"voorbeeld.recruitee.com/api/offers/": `{"offers": [{"title": "Tester", "published_at": "2026-12-18 10:00:00 UTC"}]}`,
		}, company.Board{Sponsor: sponsor, Kind: "recruitee", Slug: "voorbeeld"}, "name"},
		{"separate careers website", fakeweb.Sites{
			"voorbeeldlabs.nl":          `Voorbeeld Labs`,
			"werkenbijvoorbeeldlabs.nl": `<a href="/1">PLC Engineer</a>`,
		}, company.Board{Sponsor: sponsor, Kind: "page", Slug: "https://werkenbijvoorbeeldlabs.nl"}, "name"},
		{"jobs at a job site are not its own", fakeweb.Sites{
			"voorbeeldlabs.nl":                        `Voorbeeld Labs <a href="https://www.linkedin.com/company/voorbeeld/jobs">Jobs</a>`,
			"www.linkedin.com/company/voorbeeld/jobs": `<a href="/jobs/1">Backend Developer</a>`,
		}, company.Board{Sponsor: sponsor}, "name"},
		{"address for sale", fakeweb.Sites{"voorbeeldlabs.nl": `voorbeeldlabs.nl: this domain is for sale`}, company.Board{Sponsor: sponsor}, ""},
		{"website of someone else", fakeweb.Sites{"voorbeeldlabs.nl": `Bakery Jansen <a href="/jobs">Jobs</a>`}, company.Board{Sponsor: sponsor}, ""},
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

func TestCompaniesDoNotStartTogether(t *testing.T) {
	var mu sync.Mutex
	var asked []time.Time
	web := fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		mu.Lock()
		defer mu.Unlock()
		if r.URL.Host == "voorbeeld.nl" {
			asked = append(asked, time.Now())
		}
		w.WriteHeader(http.StatusNotFound)
	})
	pause := 20 * time.Millisecond
	Websites{Internet: &http.Client{Transport: web}, Pause: pause}.Search([]vacancy.Sponsor{{Name: "Voorbeeld"}, {Name: "Voorbeeld"}})
	if len(asked) != 2 || asked[1].Sub(asked[0]) < pause/2 {
		t.Errorf("got %v", asked)
	}
}
