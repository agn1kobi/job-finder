package search

import (
	"net"
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/jobsite"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

const (
	searchers = 50
	maxPages  = 8
)

// Websites looks on the internet for the website and the jobs page of a company.
type Websites struct{ Internet *http.Client }

// NewWebsites gives up early on an address where nothing answers, because most guesses are wrong.
func NewWebsites() Websites {
	dialer := &net.Dialer{Timeout: 3 * time.Second}
	transport := &http.Transport{DialContext: dialer.DialContext, TLSHandshakeTimeout: 3 * time.Second, ForceAttemptHTTP2: true, IdleConnTimeout: 10 * time.Second}
	return Websites{Internet: &http.Client{Timeout: 10 * time.Second, Transport: transport}}
}

func (w Websites) Search(sponsors []vacancy.Sponsor) []company.Found {
	var wait sync.WaitGroup
	slots := make(chan struct{}, searchers)
	found := make([]company.Found, len(sponsors))
	for i, sponsor := range sponsors {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			found[i] = checkSponsor(w.Internet, sponsor)
		})
	}
	wait.Wait()
	return found
}

func checkSponsor(client *http.Client, sponsor vacancy.Sponsor) company.Found {
	found := company.Found{Board: company.Board{Sponsor: sponsor}}
	site := findWebsite(client, sponsor)
	if site == nil {
		return found
	}
	found.Website, found.Proof = site.home.URL.String(), site.proof
	pages := careersPages(client, site.home, sponsor)
	if slices.ContainsFunc(append(pages, site.home), func(page *webpage.Page) bool { return showsKvK(page, sponsor) }) {
		found.Proof = "kvk"
	}
	found.Board = bestBoard(client, sponsor, pages)
	return found
}

func firstPage(client *http.Client, addresses ...string) *webpage.Page {
	for _, address := range addresses {
		if page, err := webpage.Read(client, address); err == nil {
			return page
		}
	}
	return nil
}

var (
	brackets  = regexp.MustCompile(`\(.*?\)`)
	extraWord = regexp.MustCompile(`\b(holding|group|groep|nederland|netherlands|the netherlands|benelux|europe|international|stichting|coöperatie)\b`)
)

func nameWords(company string) string {
	return vacancy.Words(vacancy.WithoutLegalForm(brackets.ReplaceAllString(company, " ")))
}

func siteNames(company string) []string {
	full := nameWords(company)
	short := vacancy.Words(extraWord.ReplaceAllString(full, " "))
	var names []string
	for _, name := range []string{full, short} {
		for _, between := range []string{"", "-"} {
			guess := strings.ReplaceAll(name, " ", between)
			if len(guess) > 2 && !slices.Contains(names, guess) {
				names = append(names, guess)
			}
		}
	}
	return names
}

var forSale = regexp.MustCompile(`(?i)domain (name )?(is |may be )?for sale|buy this domain|domein(naam)? (is )?te koop|parked (free|domain)`)

func isUsable(page *webpage.Page, sponsor vacancy.Sponsor) bool {
	return !isOfSomebodyElse(page.URL, sponsor) && !forSale.MatchString(page.HTML)
}

func isSiteOf(page *webpage.Page, sponsor vacancy.Sponsor) bool {
	if !isUsable(page, sponsor) {
		return false
	}
	text := strings.ReplaceAll(vacancy.Words(page.Doc.Text()), " ", "")
	return slices.ContainsFunc(siteNames(sponsor.Name), func(name string) bool {
		return strings.Contains(text, strings.ReplaceAll(name, "-", ""))
	})
}

var careersLink = regexp.MustCompile(`(?i)career|carri[eè]re|vacatur|vacanc|\bjobs?\b|werken-?bij|werken bij|join-(us|our)|join (us|our)|work-(with|at)|open-?(positions|roles)`)

func careersPages(client *http.Client, home *webpage.Page, sponsor vacancy.Sponsor) []*webpage.Page {
	var pages []*webpage.Page
	seen := map[string]bool{home.URL.String(): true}
	queue := careersLinks(home, sponsor, seen)
	if len(queue) == 0 {
		for _, name := range siteNames(sponsor.Name) {
			queue = append(queue, "https://werkenbij"+name+".nl", "https://www.werkenbij"+name+".nl")
		}
	}
	for tried := 0; len(queue) > 0 && tried < maxPages; tried++ {
		address := queue[0]
		queue = queue[1:]
		// A link can lead to another site after all.
		if page, err := webpage.Read(client, address); err == nil && !isOfSomebodyElse(page.URL, sponsor) {
			pages = append(pages, page)
			queue = append(queue, careersLinks(page, sponsor, seen)...)
		}
	}
	return pages
}

func careersLinks(page *webpage.Page, sponsor vacancy.Sponsor, seen map[string]bool) []string {
	var found []string
	for _, link := range page.Links() {
		address := link.URL.String()
		isCareers := careersLink.MatchString(link.URL.Path) || careersLink.MatchString(link.URL.Hostname()) ||
			len(link.Text) < 40 && careersLink.MatchString(link.Text)
		if isCareers && !seen[address] && !isOfSomebodyElse(link.URL, sponsor) {
			seen[address] = true
			found = append(found, address)
		}
	}
	return found
}

var boardLinks = []struct {
	kind    string
	pattern *regexp.Regexp
}{
	{"greenhouse", regexp.MustCompile(`(?:job-)?boards(?:\.eu)?\.greenhouse\.io/(?:embed/job_board(?:/js)?\?for=)?([\w-]+)`)},
	{"greenhouse", regexp.MustCompile(`boards-api\.greenhouse\.io/v1/boards/([\w-]+)`)},
	{"recruitee", regexp.MustCompile(`([\w-]+)\.recruitee\.com`)},
	{"ashby", regexp.MustCompile(`jobs\.ashbyhq\.com/([\w.%-]+)`)},
	{"lever", regexp.MustCompile(`jobs\.lever\.co/([\w-]+)`)},
	{"smartrecruiters", regexp.MustCompile(`(?:careers|jobs)\.smartrecruiters\.com/([\w-]+)`)},
	{"personio", regexp.MustCompile(`([\w-]+)\.jobs\.personio\.(?:de|com)`)},
	{"teamtailor", regexp.MustCompile(`([\w-]+\.teamtailor\.com)`)},
}

var notSlug = regexp.MustCompile(`(?i)^(www|api|app|embed|static|assets|cdn|careers?|jobs|support|help|docs)(\.|$)`)

func boardsOn(page *webpage.Page, sponsor vacancy.Sponsor) []company.Board {
	var boards []company.Board
	add := func(kind, slug string) {
		b := company.Board{Sponsor: sponsor, Kind: kind, Slug: slug}
		if !notSlug.MatchString(slug) && !slices.Contains(boards, b) {
			boards = append(boards, b)
		}
	}
	for _, link := range boardLinks {
		for _, match := range link.pattern.FindAllStringSubmatch(page.HTML, -1) {
			add(link.kind, match[1])
		}
	}
	// Teamtailor also runs under the company's own address.
	if strings.Contains(page.HTML, "teamtailor-cdn.com") {
		boards = append(boards, company.Board{Sponsor: sponsor, Kind: "teamtailor", Slug: page.URL.Host})
	}
	return boards
}

func bestBoard(client *http.Client, sponsor vacancy.Sponsor, pages []*webpage.Page) company.Board {
	for _, page := range pages {
		for _, b := range boardsOn(page, sponsor) {
			if jobs, err := jobsite.Fetch(client, b); err == nil && len(jobs) > 0 {
				return b
			}
		}
	}
	best, most := company.Board{Sponsor: sponsor}, -1
	for _, page := range pages {
		if count := len(jobsite.JobsOnPage(page, sponsor)); count > most {
			best, most = company.Board{Sponsor: sponsor, Kind: "page", Slug: page.URL.String()}, count
		}
	}
	return best
}
