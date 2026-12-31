package search

import (
	"net/http"
	"path/filepath"
	"slices"
	"testing"

	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func TestCheckSponsor(t *testing.T) {
	sponsor := vacancy.Sponsor{Name: "Voorbeeld Labs B.V.", KvK: "08013836"}
	tests := []struct {
		name  string
		web   fakeweb.Sites
		want  board.Board
		proof string
	}{
		{"own page, through two links", fakeweb.Sites{
			"voorbeeldlabs.nl":           `Voorbeeld Labs <a href="/werken">Werken bij ons</a>`,
			"voorbeeldlabs.nl/werken":    `<a href="/vacatures">Alle vacatures</a>`,
			"voorbeeldlabs.nl/vacatures": `<a href="/vacatures/1">Backend Developer</a> KvK 08013836`,
		}, board.Board{Sponsor: sponsor, Kind: "page", Slug: "https://voorbeeldlabs.nl/vacatures"}, "kvk"},
		{"a job site wins", fakeweb.Sites{
			"voorbeeldlabs.com":                   `Voorbeeld Labs <a href="/careers">Careers</a>`,
			"voorbeeldlabs.com/careers":           `<a href="https://voorbeeld.recruitee.com/">Jobs</a> <a href="/x">Backend Developer</a>`,
			"voorbeeld.recruitee.com/api/offers/": `{"offers": [{"title": "Tester", "published_at": "2026-12-18 10:00:00 UTC"}]}`,
		}, board.Board{Sponsor: sponsor, Kind: "recruitee", Slug: "voorbeeld"}, "name"},
		{"separate careers website", fakeweb.Sites{
			"voorbeeldlabs.nl":          `Voorbeeld Labs`,
			"werkenbijvoorbeeldlabs.nl": `<a href="/1">PLC Engineer</a>`,
		}, board.Board{Sponsor: sponsor, Kind: "page", Slug: "https://werkenbijvoorbeeldlabs.nl"}, "name"},
		{"address for sale", fakeweb.Sites{"voorbeeldlabs.nl": `voorbeeldlabs.nl: this domain is for sale`}, board.Board{Sponsor: sponsor}, ""},
		{"website of someone else", fakeweb.Sites{"voorbeeldlabs.nl": `Bakery Jansen <a href="/jobs">Jobs</a>`}, board.Board{Sponsor: sponsor}, ""},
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

func TestFoundFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "companies.csv")
	found := []Found{
		{board.Board{Sponsor: vacancy.Sponsor{Name: "Example, Labs", KvK: "08013836"}, Kind: "page", Slug: "https://example.com/jobs"}, "https://example.com", "name", "2026-12-30"},
		{board.Board{Sponsor: vacancy.Sponsor{Name: "Nothing", KvK: "1"}, Kind: "", Slug: ""}, "", "", "2026-12-30"},
	}
	if err := SaveFound(path, found); err != nil {
		t.Fatal(err)
	}
	if got, err := ReadFound(path); err != nil || !slices.Equal(got, found) {
		t.Errorf("got %v and %v", got, err)
	}
	chosen := []board.Board{{Sponsor: vacancy.Sponsor{Name: "Chosen", KvK: "2"}, Kind: "lever", Slug: "chosen"}}
	boards, err := AllBoards(chosen, path)
	if err != nil || len(boards) != 2 || boards[1] != found[0].Board {
		t.Errorf("boards = %v and %v", boards, err)
	}
}
