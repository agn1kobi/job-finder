package search

import (
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func TestJobsPageAt(t *testing.T) {
	web := fakeweb.Sites{
		"example.com":      `Home <a href="/jobs">Jobs</a>`,
		"example.com/jobs": `<a href="/jobs/1">Backend Developer</a>`,
		"example.org":      `Home`,
		"example.org/jobs": `Nothing now`,
	}
	for website, want := range map[string]string{
		"https://example.com":      "https://example.com/jobs",
		"https://example.com/jobs": "https://example.com/jobs",
		"https://example.org":      "",
		"https://example.org/jobs": "https://example.org/jobs",
	} {
		t.Run(website, func(t *testing.T) {
			got, err := Websites{Internet: &http.Client{Transport: web}}.JobsPageAt(vacancy.Sponsor{Name: "Voorbeeld"}, website)
			if err != nil || got.Slug != want {
				t.Errorf("got %+v and %v, want %q", got, err, want)
			}
		})
	}
}

func TestNoJobsPageAtAWebsiteThatIsDown(t *testing.T) {
	got, err := Websites{Internet: &http.Client{Transport: fakeweb.Sites{}}}.JobsPageAt(vacancy.Sponsor{}, "https://example.com")
	if err == nil || got != (company.Board{}) {
		t.Errorf("got %+v and %v", got, err)
	}
}
