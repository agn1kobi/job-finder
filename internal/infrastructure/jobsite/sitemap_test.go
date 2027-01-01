package jobsite

import (
	"fmt"
	"net/http"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

const jobPage = `<h1>Backend Developer</h1><p>Utrecht</p>`

func jobsOfEmptyPage(sites fakeweb.Sites) []vacancy.Job {
	sites["example.com/jobs"] = `<div id="app"></div>`
	board := company.Board{Sponsor: vacancy.Sponsor{Name: "Example", KvK: "1"}, Kind: "page", Slug: "https://example.com/jobs"}
	return Sites{Internet: &http.Client{Transport: sites}}.FetchAll([]company.Board{board})[0].Jobs
}

func TestAnEmptyJobsPageUsesTheSitemap(t *testing.T) {
	jobs := jobsOfEmptyPage(fakeweb.Sites{
		"example.com/sitemap.xml":            `<urlset><url><loc>https://example.com/jobs/backend-developer</loc></url></urlset>`,
		"example.com/jobs/backend-developer": jobPage,
	})
	if len(jobs) != 1 || jobs[0].Role != "Backend Developer" || jobs[0].Location != "Utrecht" {
		t.Errorf("got %+v", jobs)
	}
}

func TestRobotsSaysWhereTheSitemapIs(t *testing.T) {
	jobs := jobsOfEmptyPage(fakeweb.Sites{
		"example.com/robots.txt":             "User-agent: *\nSitemap: https://example.com/all.xml\n",
		"example.com/all.xml":                `<sitemapindex><sitemap><loc>https://example.com/jobs.xml</loc></sitemap></sitemapindex>`,
		"example.com/jobs.xml":               `<urlset><url><loc>https://example.com/jobs/backend-developer</loc></url></urlset>`,
		"example.com/jobs/backend-developer": jobPage,
	})
	if len(jobs) != 1 {
		t.Errorf("got %+v", jobs)
	}
}

func TestPagesInASitemapThatAreNoOpenJob(t *testing.T) {
	lastMonth := time.Now().AddDate(0, -1, 0).Format(time.DateOnly)
	tests := []struct{ name, entry, page string }{
		{"blog", `<loc>https://example.com/blog/backend-developer</loc>`, jobPage},
		{"other website", `<loc>https://example.org/jobs/backend-developer</loc>`, jobPage},
		{"old", `<loc>https://example.com/jobs/backend-developer</loc><lastmod>2020-01-01</lastmod>`, jobPage},
		{"closed", `<loc>https://example.com/jobs/backend-developer</loc><lastmod>` + lastMonth + `</lastmod>`, `<h1>Backend Developer</h1>Gearchiveerd`},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			jobs := jobsOfEmptyPage(fakeweb.Sites{
				"example.com/sitemap.xml":            `<urlset><url>` + tt.entry + `</url></urlset>`,
				"example.com/blog/backend-developer": tt.page,
				"example.org/jobs/backend-developer": tt.page,
				"example.com/jobs/backend-developer": tt.page,
			})
			if len(jobs) != 0 {
				t.Errorf("got %+v", jobs)
			}
		})
	}
}

func TestAJobAddressWithANumberBehindIt(t *testing.T) {
	jobs := jobsOfEmptyPage(fakeweb.Sites{
		"example.com/sitemap.xml":                           `<urlset><url><loc>https://example.com/job/Utrecht-Backend-Developer/123456/</loc></url></urlset>`,
		"example.com/job/Utrecht-Backend-Developer/123456/": jobPage,
	})
	if len(jobs) != 1 || jobs[0].Role != "Backend Developer" {
		t.Errorf("got %+v", jobs)
	}
}

func TestThePlaceOfAJobCanBeOnlyInItsAddress(t *testing.T) {
	jobs := jobsOfEmptyPage(fakeweb.Sites{
		"example.com/sitemap.xml":                           `<urlset><url><loc>https://example.com/job/Utrecht-Backend-Developer/123456/</loc></url></urlset>`,
		"example.com/job/Utrecht-Backend-Developer/123456/": `<h1>Backend Developer</h1>`,
	})
	if len(jobs) != 1 || jobs[0].Location != "Utrecht" {
		t.Errorf("got %+v", jobs)
	}
}

func TestDutchJobsComeBeforeTheManyJobsAbroad(t *testing.T) {
	sites := fakeweb.Sites{"example.com/job/Utrecht-Backend-Developer/99/": jobPage}
	entries := ""
	for i := range maxHiddenJobs {
		entries += fmt.Sprintf(`<url><loc>https://example.com/job/Paris-Backend-Developer/%d/</loc></url>`, i)
	}
	sites["example.com/sitemap.xml"] = `<urlset>` + entries + `<url><loc>https://example.com/job/Utrecht-Backend-Developer/99/</loc></url></urlset>`
	if jobs := jobsOfEmptyPage(sites); len(jobs) != 1 {
		t.Errorf("got %+v", jobs)
	}
}
