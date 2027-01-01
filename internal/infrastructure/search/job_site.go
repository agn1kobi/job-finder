package search

import (
	"net/http"
	"slices"
	"strings"

	"golang.org/x/net/publicsuffix"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/jobsite"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

// Companies mostly use the name from their website on a job site, and some put "bv" behind it.
var nameOnSite = []struct{ kind, slug string }{
	{"recruitee", "*"}, {"recruitee", "*bv"},
	{"teamtailor", "*.teamtailor.com"}, {"teamtailor", "*bv.teamtailor.com"},
	{"greenhouse", "*"}, {"ashby", "*"}, {"lever", "*"}, {"smartrecruiters", "*"}, {"hibob", "*"}, {"bamboohr", "*"},
}

// boardByName gives back the board it got, unless the company has jobs on a job site. A company
// abroad can have the same name there, so only one with a job in the Netherlands counts.
func boardByName(client *http.Client, home *webpage.Page, board company.Board) company.Board {
	domain, err := publicsuffix.EffectiveTLDPlusOne(home.URL.Hostname())
	label, _, _ := strings.Cut(domain, ".")
	name := strings.ReplaceAll(label, "-", "")
	if err != nil || len(name) < 4 {
		return board
	}
	for _, site := range nameOnSite {
		guess := company.Board{Sponsor: board.Sponsor, Kind: site.kind, Slug: strings.Replace(site.slug, "*", name, 1)}
		if jobs, err := jobsite.Fetch(client, guess); err == nil && slices.ContainsFunc(jobs, vacancy.InNetherlands) {
			return guess
		}
	}
	return board
}

type polite struct {
	next  http.RoundTripper
	sites map[string]chan struct{}
}

// oneAtATime sends each job site one request at a time, because they refuse a program that asks too much.
func oneAtATime(next http.RoundTripper) http.RoundTripper {
	sites := map[string]chan struct{}{}
	for _, site := range []string{"recruitee.com", "teamtailor.com", "greenhouse.io", "ashbyhq.com", "lever.co", "smartrecruiters.com", "personio.de", "hibob.com", "bamboohr.com"} {
		sites[site] = make(chan struct{}, 1)
	}
	return polite{next, sites}
}

func (p polite) RoundTrip(request *http.Request) (*http.Response, error) {
	parts := strings.Split(request.URL.Hostname(), ".")
	turn, isJobSite := p.sites[strings.Join(parts[max(0, len(parts)-2):], ".")]
	if !isJobSite {
		return p.next.RoundTrip(request)
	}
	select {
	case turn <- struct{}{}:
		defer func() { <-turn }()
		return p.next.RoundTrip(request)
	case <-request.Context().Done():
		return nil, request.Context().Err()
	}
}
