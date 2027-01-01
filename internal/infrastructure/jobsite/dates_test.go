package jobsite

import (
	"net/http"
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func readDates(jobs ...vacancy.Job) []vacancy.Job {
	return Sites{&http.Client{Transport: fakeweb.Sites{
		"example.com/dated":   `<script>{"datePosted":"2026-12-08"}</script>`,
		"example.com/undated": `<p>Backend Engineer</p>`,
	}}}.ReadDates(jobs)
}

func TestReadDatesTakesTheDateFromThePage(t *testing.T) {
	job := vacancy.Job{URL: "https://example.com/dated"}
	want := job
	want.PostedOn = time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	if got := readDates(job); !slices.Equal(got, []vacancy.Job{want}) {
		t.Errorf("got %v", got)
	}
}

func TestReadDatesKeepsAJobWithoutDate(t *testing.T) {
	job := vacancy.Job{URL: "https://example.com/undated"}
	if got := readDates(job); !slices.Equal(got, []vacancy.Job{job}) {
		t.Errorf("got %v", got)
	}
}

func TestReadDatesLeavesOutAPageThatCannotBeRead(t *testing.T) {
	if got := readDates(vacancy.Job{URL: "https://example.com/gone"}); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}
