package search

import (
	"testing"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

func TestWorkdaySite(t *testing.T) {
	for link, want := range map[string]string{
		"https://voorbeeld.wd3.myworkdayjobs.com/Careers":                          "voorbeeld.wd3.myworkdayjobs.com/Careers",
		"https://voorbeeld.wd3.myworkdayjobs.com/en-US/Careers":                    "voorbeeld.wd3.myworkdayjobs.com/Careers",
		"https://voorbeeld.wd103.myworkdayjobs.com/nl-NL/Work/job/Delft/Tester_12": "voorbeeld.wd103.myworkdayjobs.com/Work",
		"https://www.myworkdayjobs.com":                                            "",
		"https://voorbeeld.nl/jobs":                                                "",
	} {
		t.Run(link, func(t *testing.T) {
			if got := workdaySite([]*webpage.Page{{HTML: `<a href="` + link + `">Jobs</a>`}}); got != want {
				t.Errorf("got %q, want %q", got, want)
			}
		})
	}
}

const careersOnWorkday = `Working here is fun <a href="https://voorbeeldlabs.wd3.myworkdayjobs.com/en-US/Careers">Search</a>`

func TestACompanyWithItsJobsOnWorkday(t *testing.T) {
	got := boardWith(fakeweb.Sites{
		"voorbeeldlabs.nl":         `Voorbeeld Labs <a href="/careers">Careers</a>`,
		"voorbeeldlabs.nl/careers": careersOnWorkday,
	})
	if got != "voorbeeldlabs.wd3.myworkdayjobs.com/Careers" {
		t.Errorf("got %q", got)
	}
}

func TestAJobsPageWithJobsWinsFromWorkday(t *testing.T) {
	got := boardWith(fakeweb.Sites{
		"voorbeeldlabs.nl":         `Voorbeeld Labs <a href="/careers">Careers</a>`,
		"voorbeeldlabs.nl/careers": careersOnWorkday + oneJob,
	})
	if got != "https://voorbeeldlabs.nl/careers" {
		t.Errorf("got %q", got)
	}
}
