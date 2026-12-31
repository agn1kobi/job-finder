package board

import (
	"net/http"
	"net/url"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
	"github.com/agn1kobi/job-finder/internal/webpage"
)

func pageAt(t *testing.T, address, html string) *webpage.Page {
	t.Helper()
	parsed, err := url.Parse(address)
	if err != nil {
		t.Fatal(err)
	}
	page, err := webpage.Read(&http.Client{Transport: fakeweb.Sites{parsed.Host + parsed.Path: html}}, address)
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
			for _, job := range JobsOnPage(pageAt(t, tt.address, tt.html), vacancy.Sponsor{Name: "Example", KvK: "1"}) {
				got = append(got, job.Role+" @ "+job.Location)
			}
			if strings.Join(got, "; ") != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}
