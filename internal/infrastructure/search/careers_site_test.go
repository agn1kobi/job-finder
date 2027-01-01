package search

import (
	"maps"
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

// boardWith searches the jobs page of Voorbeeld Labs, which has a website without jobs at voorbeeldlabs.nl.
func boardWith(web fakeweb.Sites) string {
	sites := fakeweb.Sites{"voorbeeldlabs.nl": `<title>Home</title> Voorbeeld Labs`}
	maps.Copy(sites, web)
	return checkSponsor(&http.Client{Transport: sites}, vacancy.Sponsor{Name: "Voorbeeld Labs B.V."}).Slug
}

const oneJob = `<a href="/1">Backend Developer</a>`

func TestFindsACareersSite(t *testing.T) {
	for _, host := range []string{"careers.voorbeeldlabs.nl", "vacatures.voorbeeldlabs.nl", "werkenbijvoorbeeldlabs.com", "werkenbij-voorbeeldlabs.nl"} {
		t.Run(host, func(t *testing.T) {
			if got := boardWith(fakeweb.Sites{host: oneJob}); got != "https://"+host {
				t.Errorf("got %q", got)
			}
		})
	}
}

func TestFollowsTheLinksOfACareersSite(t *testing.T) {
	got := boardWith(fakeweb.Sites{
		"careers.voorbeeldlabs.nl":      `<a href="/jobs">All jobs</a>`,
		"careers.voorbeeldlabs.nl/jobs": oneJob,
	})
	if got != "https://careers.voorbeeldlabs.nl/jobs" {
		t.Errorf("got %q", got)
	}
}

func TestACareersSiteWinsFromAPageWithoutJobs(t *testing.T) {
	got := boardWith(fakeweb.Sites{
		"voorbeeldlabs.nl":         `Voorbeeld Labs <a href="/careers">Careers</a>`,
		"voorbeeldlabs.nl/careers": `Working here is fun`,
		"careers.voorbeeldlabs.nl": oneJob,
	})
	if got != "https://careers.voorbeeldlabs.nl" {
		t.Errorf("got %q", got)
	}
}

func TestACareersSiteWithoutJobsDoesNotWinFromAPage(t *testing.T) {
	got := boardWith(fakeweb.Sites{
		"voorbeeldlabs.nl":         `Voorbeeld Labs <a href="/careers">Careers</a>`,
		"voorbeeldlabs.nl/careers": `Working here is fun`,
		"careers.voorbeeldlabs.nl": `Nothing now`,
	})
	if got != "https://voorbeeldlabs.nl/careers" {
		t.Errorf("got %q", got)
	}
}

func TestTheHomePageIsNoCareersSite(t *testing.T) {
	if got := boardWith(fakeweb.Sites{"jobs.voorbeeldlabs.nl": `<title>Home</title> Voorbeeld Labs`}); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestACareersSiteThatMentionsTheCompany(t *testing.T) {
	if got := boardWith(fakeweb.Sites{"voorbeeldlabsjobs.com": `Voorbeeld Labs ` + oneJob}); got != "https://voorbeeldlabsjobs.com" {
		t.Errorf("got %q", got)
	}
}

func TestACareersAddressThatLeadsToSomeoneElse(t *testing.T) {
	web := fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		switch r.URL.Host {
		case "voorbeeldlabs.nl":
			w.Write([]byte(`Voorbeeld Labs`))
		case "jobs.voorbeeldlabs.nl":
			http.Redirect(w, r, "https://banen.example", http.StatusFound)
		case "banen.example":
			w.Write([]byte(oneJob))
		default:
			http.NotFound(w, r)
		}
	})
	if got := checkSponsor(&http.Client{Transport: web}, vacancy.Sponsor{Name: "Voorbeeld Labs B.V."}).Slug; got != "" {
		t.Errorf("got %q", got)
	}
}

// shortNamed searches the jobs page of a company with a shorter name on its website, voorbeeld.nl.
func shortNamed(careersSite string) string {
	web := fakeweb.Sites{"voorbeeld.nl": `Voorbeeld Kaas`, "voorbeeldjobs.com": careersSite}
	return checkSponsor(&http.Client{Transport: web}, vacancy.Sponsor{Name: "Voorbeeld Kaas B.V."}).Slug
}

func TestACareersSiteWithOnlyTheShortName(t *testing.T) {
	if got := shortNamed(`Work at Voorbeeld ` + oneJob); got != "https://voorbeeldjobs.com" {
		t.Errorf("got %q", got)
	}
}

func TestACareersSiteThatLinksToTheWebsite(t *testing.T) {
	if got := shortNamed(`<a href="https://www.voorbeeld.nl/over-ons">About us</a> ` + oneJob); got != "https://voorbeeldjobs.com" {
		t.Errorf("got %q", got)
	}
}

func TestACareersSiteWithoutNameOrLink(t *testing.T) {
	if got := shortNamed(`Voorbeelden ` + oneJob); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestACareersSiteOfACompanyWithALongerName(t *testing.T) {
	if got := boardWith(fakeweb.Sites{"voorbeeldlabsjobs.com": `Voorbeeld Labsen ` + oneJob}); got != "" {
		t.Errorf("got %q", got)
	}
}

func TestACareersSiteOfSomeoneElse(t *testing.T) {
	if got := boardWith(fakeweb.Sites{"voorbeeldlabsjobs.com": oneJob}); got != "" {
		t.Errorf("got %q", got)
	}
}
