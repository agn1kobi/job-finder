package search

import (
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

// startEvery spreads the work. Google Cloud wants a second server when the processor is busy for more
// than about half of the time. We have only one, so it then refuses the page: "Rate exceeded".
const startEvery = 500 * time.Millisecond

// Websites looks on the internet for the website and the jobs page of a company.
type Websites struct {
	Internet *http.Client
	Pause    time.Duration // between the start of one company and the next
}

// NewWebsites gives up early on an address where nothing answers, because most guesses are wrong.
func NewWebsites() Websites {
	return Websites{Internet: webpage.NewPatientClient(1, 3*time.Second, 10*time.Second), Pause: startEvery}
}

func (w Websites) Search(sponsors []vacancy.Sponsor) []company.Found {
	var wait sync.WaitGroup
	slots := make(chan struct{}, searchers)
	found := make([]company.Found, len(sponsors))
	for i, sponsor := range sponsors {
		time.Sleep(w.Pause)
		slots <- struct{}{}
		wait.Go(func() {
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
	found.Board = findBoard(client, site.home, pages, sponsor)
	return found
}

func findBoard(client *http.Client, home *webpage.Page, pages []*webpage.Page, sponsor vacancy.Sponsor) company.Board {
	board, jobs := bestBoard(client, sponsor, pages)
	if jobs == 0 {
		board, jobs = boardOnCareersSite(client, home, board)
	}
	if jobs == 0 {
		board = boardByName(client, home, board)
	}
	if site := workdaySite(append(pages, home)); site != "" && jobs == 0 && (board.Kind == "page" || board.Kind == "") {
		board.Kind, board.Slug = "workday", site
	}
	return board
}

// JobsPageAt starts from a website that is known. That can also be the address of the jobs page itself.
func (w Websites) JobsPageAt(sponsor vacancy.Sponsor, website string) (company.Board, error) {
	home, err := webpage.Read(w.Internet, website)
	if err != nil {
		return company.Board{}, err
	}
	pages := careersPages(w.Internet, home, sponsor)
	if careersLink.MatchString(home.URL.Hostname()+home.URL.Path) || len(jobsite.JobsOnPage(home, sponsor)) > 0 {
		pages = append([]*webpage.Page{home}, pages...)
	}
	return findBoard(w.Internet, home, pages, sponsor), nil
}

// boardOnCareersSite gives back the board it got, unless a separate careers website has something better.
func boardOnCareersSite(client *http.Client, home *webpage.Page, board company.Board) (company.Board, int) {
	for _, site := range careersSites(client, home, board.Sponsor) {
		pages := append([]*webpage.Page{site}, careersPages(client, site, board.Sponsor)...)
		other, jobs := bestBoard(client, board.Sponsor, pages)
		if jobs > 0 {
			return other, jobs
		}
		if board.Kind == "" {
			board = other
		}
	}
	return board, 0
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

// spokenNames are the full name, and the name without words such as "holding".
func spokenNames(company string) []string {
	full := nameWords(company)
	return []string{full, vacancy.Words(extraWord.ReplaceAllString(full, " "))}
}

func siteNames(company string) []string {
	var names []string
	for _, name := range spokenNames(company) {
		for _, between := range []string{"", "-"} {
			guess := strings.ReplaceAll(name, " ", between)
			if len(guess) > 2 && !slices.Contains(names, guess) {
				names = append(names, guess)
			}
		}
	}
	return names
}

var forSale = regexp.MustCompile(`(?i)domain (name )?(is |may be )?for sale|buy this domain|domein(naam)? (is )?te koop|parked (free|domain)|expireddomains\.com`)

// Patterns are very slow on a large page, so this one only runs on a page with one of these words.
var saleWords = []string{"for sale", "buy this domain", "te koop", "parked free", "parked domain", "expireddomains.com"}

func isForSale(page *webpage.Page) bool {
	text := strings.ToLower(page.HTML)
	return slices.ContainsFunc(saleWords, func(words string) bool { return strings.Contains(text, words) }) && forSale.MatchString(text)
}

func isUsable(page *webpage.Page, sponsor vacancy.Sponsor) bool {
	return !isOfSomebodyElse(page.URL, sponsor) && !isForSale(page)
}

func isSiteOf(page *webpage.Page, sponsor vacancy.Sponsor) bool {
	if !isUsable(page, sponsor) {
		return false
	}
	text := strings.ReplaceAll(vacancy.Words(page.Text), " ", "")
	return slices.ContainsFunc(siteNames(sponsor.Name), func(name string) bool {
		return strings.Contains(text, strings.ReplaceAll(name, "-", ""))
	})
}

var careersLink = regexp.MustCompile(`(?i)career|carri[eè]re|vacatur|vacanc|\bjobs?\b|werken-?bij|werken bij|join-(us|our)|join (us|our)|work-(with|at)|open-?(positions|roles)`)

func careersPages(client *http.Client, home *webpage.Page, sponsor vacancy.Sponsor) []*webpage.Page {
	var pages []*webpage.Page
	seen := map[string]bool{home.URL.String(): true}
	queue := careersLinks(home, sponsor, seen)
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
	for _, link := range page.Links {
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
	site    string // patterns are slow, so they are only for pages that mention the site
	pattern *regexp.Regexp
}{
	{"greenhouse", "greenhouse.io", regexp.MustCompile(`(?:job-)?boards(?:\.eu)?\.greenhouse\.io/(?:embed/job_board(?:/js)?\?for=)?([\w-]+)`)},
	{"greenhouse", "greenhouse.io", regexp.MustCompile(`boards-api\.greenhouse\.io/v1/boards/([\w-]+)`)},
	{"recruitee", "recruitee.com", regexp.MustCompile(`([\w-]+)\.recruitee\.com`)},
	{"ashby", "ashbyhq.com", regexp.MustCompile(`jobs\.ashbyhq\.com/([\w.%-]+)`)},
	{"lever", "lever.co", regexp.MustCompile(`jobs\.lever\.co/([\w-]+)`)},
	{"smartrecruiters", "smartrecruiters.com", regexp.MustCompile(`(?:careers|jobs)\.smartrecruiters\.com/([\w-]+)`)},
	{"personio", "personio.", regexp.MustCompile(`([\w-]+)\.jobs\.personio\.(?:de|com)`)},
	{"teamtailor", "teamtailor.com", regexp.MustCompile(`([\w-]+\.teamtailor\.com)`)},
	{"hibob", "hibob.com", regexp.MustCompile(`([\w-]+)\.careers\.hibob\.com`)},
	{"bamboohr", "bamboohr.com", regexp.MustCompile(`([\w-]+)\.bamboohr\.com`)},
}

var notSlug = regexp.MustCompile(`(?i)^(www|api|app|embed|static|assets|cdn|careers?|jobs|support|help|docs|resources|images)(\.|$)`)

func boardsOn(page *webpage.Page, sponsor vacancy.Sponsor) []company.Board {
	var boards []company.Board
	add := func(kind, slug string) {
		b := company.Board{Sponsor: sponsor, Kind: kind, Slug: slug}
		if !notSlug.MatchString(slug) && !slices.Contains(boards, b) {
			boards = append(boards, b)
		}
	}
	for _, link := range boardLinks {
		if !strings.Contains(page.HTML, link.site) {
			continue
		}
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

// bestBoard also gives how many jobs are there.
func bestBoard(client *http.Client, sponsor vacancy.Sponsor, pages []*webpage.Page) (company.Board, int) {
	if board, jobs := jobSiteBoard(client, sponsor, pages); jobs > 0 {
		return board, jobs
	}
	best, most := company.Board{Sponsor: sponsor}, 0
	for _, page := range pages {
		if count := len(jobsite.JobsOnPage(page, sponsor)); best.Kind == "" || count > most {
			best, most = company.Board{Sponsor: sponsor, Kind: "page", Slug: page.URL.String()}, count
		}
	}
	return best, most
}

func jobSiteBoard(client *http.Client, sponsor vacancy.Sponsor, pages []*webpage.Page) (company.Board, int) {
	for _, page := range pages {
		for _, b := range boardsOn(page, sponsor) {
			if jobs, err := jobsite.Fetch(client, b); err == nil && len(jobs) > 0 {
				return b, len(jobs)
			}
		}
	}
	return company.Board{}, 0
}
