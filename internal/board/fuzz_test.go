package board

import (
	"net/url"
	"strings"
	"testing"

	"github.com/PuerkitoBio/goquery"

	"github.com/agn1kobi/job-finder/internal/vacancy"
	"github.com/agn1kobi/job-finder/internal/webpage"
)

var sponsor = vacancy.Sponsor{Name: "Example", KvK: "08013836"}

// checkJobs fails when a job does not belong to the company we asked for.
func checkJobs(t *testing.T, jobs []vacancy.Job) {
	t.Helper()
	for _, job := range jobs {
		if job.Company != sponsor.Name || job.KvK != sponsor.KvK {
			t.Errorf("got a job of another company: %+v", job)
		}
	}
}

// Every job site can change its answer any day. We may find no jobs then, or
// give an error, but never crash.
func FuzzParsers(f *testing.F) {
	for _, body := range []string{
		`{"jobs": [{"title": "Engineer", "location": {"name": "Utrecht"}, "first_published": "2026-12-05T03:57:35Z"}]}`,
		`{"offers": [{"title": "Engineer", "published_at": "2026-12-05 03:57:35 UTC"}]}`,
		`{"content": [{"name": "Engineer", "releasedDate": "2026-12-05T03:57:35Z"}]}`,
		`[{"text": "Engineer", "createdAt": 1796725434000, "categories": null}]`,
		`<workzag-jobs><position><name>Engineer</name><createdAt>2026-12-05</createdAt></position></workzag-jobs>`,
		`<rss><channel><item><title>Engineer</title><pubDate>Sat, 05 Dec 2026 03:57:35 +0000</pubDate></item></channel></rss>`,
		`null`, `{"jobs": null}`, ``,
	} {
		f.Add(body)
	}
	f.Fuzz(func(t *testing.T, body string) {
		for _, kind := range boardKinds {
			jobs, err := kind.parse(strings.NewReader(body), sponsor)
			if err == nil {
				checkJobs(t, jobs)
			}
		}
	})
}

func FuzzJobsOnPage(f *testing.F) {
	f.Add(`<a href="/jobs/1">Software Engineer</a><a href="mailto:x">Developer</a><a href="%zz">Tester</a>`)
	f.Add(`<ul><li><a href=""><h3>Data Engineer</h3> Utrecht</a></li></ul><a>Developer</a>`)
	f.Fuzz(func(t *testing.T, html string) {
		doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
		if err != nil {
			return
		}
		address := &url.URL{Scheme: "https", Host: "example.com", Path: "/jobs"}
		checkJobs(t, JobsOnPage(&webpage.Page{URL: address, HTML: html, Doc: doc}, sponsor))
	})
}
