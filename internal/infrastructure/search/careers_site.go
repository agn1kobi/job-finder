package search

import (
	"net/http"
	"slices"
	"strings"

	"golang.org/x/net/publicsuffix"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

// These are the words that companies really use, the most common ones first.
var (
	inFront      = []string{"careers.*", "jobs.*", "werkenbij.*", "career.*", "vacatures.*", "carriere.*", "werken.*", "join.*", "talent.*"}
	workingAt    = []string{"werkenbij*.nl", "werkenbij*.com", "werkenbij-*.nl", "werkbij*.nl", "werkenvoor*.nl", "werkenbij*.tech", "werkenbij*.eu", "werkenbij*groep.nl"}
	oftenSomeone = []string{"*careers.com", "*careers.nl", "careersat*.com", "*.careers", "*jobs.com", "*jobs.nl", "*.jobs", "workingat*.com"}
)

const maxCareersSites = 2

// careersSites finds the separate websites that a company has for its jobs.
func careersSites(client *http.Client, home *webpage.Page, sponsor vacancy.Sponsor) []*webpage.Page {
	domain, err := publicsuffix.EffectiveTLDPlusOne(home.URL.Hostname())
	if err != nil {
		return nil
	}
	label, _, _ := strings.Cut(domain, ".")
	names := unique(append([]string{label}, siteNames(sponsor.Name)...))

	var sites []*webpage.Page
	for _, page := range readCareersSites(client, home, append(fill(inFront, domain), fill(workingAt, names...)...)) {
		// The address can lead to another website, such as a general one with jobs.
		if strings.Contains(page.URL.Hostname(), label) || isAbout(page, domain, sponsor) {
			sites = append(sites, page)
		}
	}
	for _, page := range readCareersSites(client, home, fill(oftenSomeone, names...)) {
		if isAbout(page, domain, sponsor) {
			sites = append(sites, page)
		}
	}
	return sites[:min(len(sites), maxCareersSites)]
}

func fill(patterns []string, names ...string) []string {
	var hosts []string
	for _, name := range names {
		for _, pattern := range patterns {
			hosts = append(hosts, strings.Replace(pattern, "*", name, 1))
		}
	}
	return hosts
}

func readCareersSites(client *http.Client, home *webpage.Page, hosts []string) []*webpage.Page {
	var sites []*webpage.Page
	for _, page := range homePages(client, hosts) {
		if page != nil && !forSale.MatchString(page.HTML) && !isSamePage(page, home) {
			sites = append(sites, page)
		}
	}
	return sites
}

// isAbout accepts a link to the website of the company, or any name that it goes by: the one on the
// register, or the one in the address of its website. Only whole words count, because a page about
// Exampleton is not about Example.
func isAbout(page *webpage.Page, domain string, sponsor vacancy.Sponsor) bool {
	label, _, _ := strings.Cut(domain, ".")
	text := " " + vacancy.Words(page.Doc.Text()) + " "
	isNamed := slices.ContainsFunc(append(spokenNames(sponsor.Name), vacancy.Words(label)), func(name string) bool {
		return name != "" && strings.Contains(text, " "+name+" ")
	})
	return isNamed || slices.ContainsFunc(page.Links(), func(link webpage.Link) bool {
		return strings.HasSuffix("."+link.URL.Hostname(), "."+domain)
	})
}

// Some websites show their home page on every address in front of their domain.
func isSamePage(page, home *webpage.Page) bool {
	title := webpage.Clean(home.Doc.Find("title").First())
	return page.URL.String() == home.URL.String() || title != "" && title == webpage.Clean(page.Doc.Find("title").First())
}
