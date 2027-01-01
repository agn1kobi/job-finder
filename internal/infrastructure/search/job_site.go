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
