package jobsite

import (
	"net/http"
	"slices"
	"sync/atomic"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func readDetails(jobs ...vacancy.Job) []vacancy.Job {
	return Sites{&http.Client{Transport: fakeweb.Sites{
		"example.com/dated":   `<script>{"datePosted":"2026-12-08"}</script>`,
		"example.com/placed":  `<script>{"jobLocation":{"address":{"addressLocality":"Delft"}}}</script>`,
		"example.com/undated": `<p>Backend Engineer</p>`,
	}}}.ReadDetails(jobs)
}

func TestReadDetailsTakesTheDateFromThePage(t *testing.T) {
	job := vacancy.Job{URL: "https://example.com/dated"}
	want := job
	want.PostedOn = time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	if got := readDetails(job); !slices.Equal(got, []vacancy.Job{want}) {
		t.Errorf("got %v", got)
	}
}

func TestReadDetailsKeepsAJobWithoutDate(t *testing.T) {
	job := vacancy.Job{URL: "https://example.com/undated"}
	if got := readDetails(job); !slices.Equal(got, []vacancy.Job{job}) {
		t.Errorf("got %v", got)
	}
}

func TestReadDetailsLeavesOutAPageThatCannotBeRead(t *testing.T) {
	if got := readDetails(vacancy.Job{URL: "https://example.com/gone"}); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestReadDetailsTakesThePlaceFromThePage(t *testing.T) {
	if got := readDetails(vacancy.Job{URL: "https://example.com/placed"}); len(got) != 1 || got[0].Location != "Delft" {
		t.Errorf("got %v", got)
	}
}

func TestReadDetailsKeepsThePlaceOfTheJobsPage(t *testing.T) {
	if got := readDetails(vacancy.Job{URL: "https://example.com/placed", Location: "Leiden"}); len(got) != 1 || got[0].Location != "Leiden" {
		t.Errorf("got %v", got)
	}
}

// countingSite remembers the most requests that it got at once.
type countingSite struct{ now, most atomic.Int32 }

func (s *countingSite) answer(http.ResponseWriter, *http.Request) {
	now := s.now.Add(1)
	defer s.now.Add(-1)
	for most := s.most.Load(); now > most && !s.most.CompareAndSwap(most, now); most = s.most.Load() {
	}
	time.Sleep(time.Millisecond)
}

func TestReadDetailsAsksAWebsiteOnlyAFewThingsAtOnce(t *testing.T) {
	var site countingSite
	jobs := slices.Repeat([]vacancy.Job{{URL: "https://example.com/job"}}, 4*pagesAtOnce)
	Sites{&http.Client{Transport: fakeweb.Func(site.answer)}}.ReadDetails(jobs)
	if most := site.most.Load(); most > pagesAtOnce {
		t.Errorf("got %d at once", most)
	}
}
