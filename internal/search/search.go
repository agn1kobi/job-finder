// Package search downloads the register of sponsors and looks for their jobs pages.
package search

import (
	"cmp"
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"

	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/vacancy"
	"github.com/agn1kobi/job-finder/internal/webpage"
)

// Found is what the search command learned about one sponsor. Kind is empty
// when there is nothing to read.
type Found struct {
	board.Board
	Website string
	Proof   string // "kvk" when the site shows the KvK number, "name" when only the name fits
	Checked string // the day
}

var foundColumns = []string{"company", "kvk", "board", "slug", "website", "proof", "checked_on"}

const (
	searchers = 50  // companies checked at the same time
	saveEvery = 200 // stopping halfway loses at most this many
	maxPages  = 8   // pages to read for one company
)

// Files says where the search reads and writes.
type Files struct {
	Register string // every sponsor, from DownloadRegister
	Boards   string // the boards you chose yourself
	Found    string // what the search learned
}

// Sponsors is the search command. It goes on where it stopped last time.
func Sponsors(client *http.Client, files Files, limit int) error {
	todo, found, err := sponsorsToCheck(files)
	if err != nil {
		return err
	}
	left := len(todo)
	todo = todo[:min(limit, left)]
	for batch := range slices.Chunk(todo, saveEvery) {
		found = append(found, checkSponsors(client, batch)...)
		if err := SaveFound(files.Found, found); err != nil {
			return err
		}
		left -= len(batch)
		sites, boards := countFound(found)
		fmt.Printf("%d checked, %d websites, %d with a jobs page, %d companies left\n", len(found), sites, boards, left)
	}
	return nil
}

func countFound(found []Found) (sites, boards int) {
	for _, f := range found {
		if f.Website != "" {
			sites++
		}
		if f.Kind != "" {
			boards++
		}
	}
	return sites, boards
}

// sponsorsToCheck returns the sponsors that were not checked yet and are not
// in boards.csv, and what earlier searches found.
func sponsorsToCheck(files Files) ([]vacancy.Sponsor, []Found, error) {
	sponsors, err := readRegister(files.Register)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil, errors.New("run the register command first")
	}
	if err != nil {
		return nil, nil, err
	}
	boards, err := board.ReadList(files.Boards)
	if err != nil {
		return nil, nil, err
	}
	found, err := ReadFound(files.Found)
	if err != nil {
		return nil, nil, err
	}
	known := map[string]bool{}
	for _, b := range boards {
		known[b.Sponsor.KvK] = true
	}
	for _, f := range found {
		known[f.Sponsor.KvK] = true
	}
	todo := slices.DeleteFunc(sponsors, func(s vacancy.Sponsor) bool { return known[s.KvK] })
	techFirst(todo)
	return todo, found, nil
}

var techName = regexp.MustCompile(`(?i)tech|soft|data|digital|robot|system|cloud|cyber|automat|electron|\b(ai|it|ict|labs?)\b`)

// techFirst moves companies with a technical name to the front, so the first
// searches give the most jobs.
func techFirst(sponsors []vacancy.Sponsor) {
	rank := func(s vacancy.Sponsor) int {
		if techName.MatchString(s.Name) {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(sponsors, func(a, b vacancy.Sponsor) int { return cmp.Compare(rank(a), rank(b)) })
}

func checkSponsors(client *http.Client, sponsors []vacancy.Sponsor) []Found {
	var wait sync.WaitGroup
	slots := make(chan struct{}, searchers)
	found := make([]Found, len(sponsors))
	for i, sponsor := range sponsors {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			found[i] = checkSponsor(client, sponsor)
			found[i].Checked = time.Now().Format(time.DateOnly)
		})
	}
	wait.Wait()
	return found
}

// checkSponsor looks for the website of a company and the best place on it
// to read jobs. Not finding anything is normal, so it gives no error.
func checkSponsor(client *http.Client, sponsor vacancy.Sponsor) Found {
	found := Found{Board: board.Board{Sponsor: sponsor}}
	home := findWebsite(client, sponsor)
	if home == nil {
		return found
	}
	found.Website = home.URL.String()
	pages := careersPages(client, home, sponsor)
	found.Proof = "name"
	for _, page := range append(pages, home) {
		if len(sponsor.KvK) == 8 && strings.Contains(page.HTML, sponsor.KvK) {
			found.Proof = "kvk"
		}
	}
	found.Board = bestBoard(client, sponsor, pages)
	return found
}

// findWebsite tries the addresses that fit the name of the company.
func findWebsite(client *http.Client, sponsor vacancy.Sponsor) *webpage.Page {
	for _, name := range siteNames(sponsor.Name) {
		for _, ending := range []string{".nl", ".com"} {
			page := firstPage(client, "https://"+name+ending, "https://www."+name+ending)
			if page != nil && isSiteOf(page, sponsor) {
				return page
			}
		}
	}
	return nil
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

// siteNames guesses the name in the web address: "Example Labs Europe B.V."
// can be exampleeurope, example-labs-europe, examplelabs or example-labs.
func siteNames(company string) []string {
	full := vacancy.Words(vacancy.WithoutLegalForm(brackets.ReplaceAllString(company, " ")))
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

// isSiteOf is false for an address that is for sale, and for a website that
// never shows the name of the company.
func isSiteOf(page *webpage.Page, sponsor vacancy.Sponsor) bool {
	if forSale.MatchString(page.HTML) {
		return false
	}
	text := strings.ReplaceAll(vacancy.Words(page.Doc.Text()), " ", "")
	return slices.ContainsFunc(siteNames(sponsor.Name), func(name string) bool {
		return strings.Contains(text, strings.ReplaceAll(name, "-", ""))
	})
}

var careersLink = regexp.MustCompile(`(?i)career|carri[eè]re|vacatur|vacanc|\bjobs?\b|werken-?bij|werken bij|join-(us|our)|join (us|our)|work-(with|at)|open-?(positions|roles)`)

// careersPages follows links such as "Vacatures" and "Careers", also from one
// careers page to the next: "Working here" often leads to "All vacancies".
func careersPages(client *http.Client, home *webpage.Page, sponsor vacancy.Sponsor) []*webpage.Page {
	var pages []*webpage.Page
	seen := map[string]bool{home.URL.String(): true}
	queue := careersLinks(home, seen)
	if len(queue) == 0 {
		for _, name := range siteNames(sponsor.Name) {
			queue = append(queue, "https://werkenbij"+name+".nl", "https://www.werkenbij"+name+".nl")
		}
	}
	for tried := 0; len(queue) > 0 && tried < maxPages; tried++ {
		address := queue[0]
		queue = queue[1:]
		if page, err := webpage.Read(client, address); err == nil {
			pages = append(pages, page)
			queue = append(queue, careersLinks(page, seen)...)
		}
	}
	return pages
}

func careersLinks(page *webpage.Page, seen map[string]bool) []string {
	var found []string
	for _, link := range page.Links() {
		address := link.URL.String()
		isCareers := careersLink.MatchString(link.URL.Path) || careersLink.MatchString(link.URL.Hostname()) ||
			len(link.Text) < 40 && careersLink.MatchString(link.Text)
		if isCareers && !seen[address] {
			seen[address] = true
			found = append(found, address)
		}
	}
	return found
}

// boardLinks recognises the job sites in the text of a page. The part in
// brackets is the slug.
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

// Parts of these addresses that belong to the job site and not to a company.
var notSlug = regexp.MustCompile(`(?i)^(www|api|app|embed|static|assets|cdn|careers|jobs|support|help|docs)(\.|$)`)

// boardsOn returns the job boards that a page links to.
func boardsOn(page *webpage.Page, sponsor vacancy.Sponsor) []board.Board {
	var boards []board.Board
	add := func(kind, slug string) {
		b := board.Board{Sponsor: sponsor, Kind: kind, Slug: slug}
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
		boards = append(boards, board.Board{Sponsor: sponsor, Kind: "teamtailor", Slug: page.URL.Host})
	}
	return boards
}

// bestBoard prefers a job site, because it gives dates and locations. If
// there is none, it takes the careers page with the most technical jobs.
func bestBoard(client *http.Client, sponsor vacancy.Sponsor, pages []*webpage.Page) board.Board {
	for _, page := range pages {
		for _, b := range boardsOn(page, sponsor) {
			if jobs, err := board.Fetch(client, b); err == nil && len(jobs) > 0 {
				return b
			}
		}
	}
	best, most := board.Board{Sponsor: sponsor}, -1
	for _, page := range pages {
		if count := len(board.JobsOnPage(page, sponsor)); count > most {
			best, most = board.Board{Sponsor: sponsor, Kind: "page", Slug: page.URL.String()}, count
		}
	}
	return best
}

// readRegister reads the file that the register command saved.
func readRegister(path string) ([]vacancy.Sponsor, error) {
	lines, err := readCSV(path)
	if err != nil {
		return nil, err
	}
	var sponsors []vacancy.Sponsor
	for _, line := range lines {
		sponsors = append(sponsors, vacancy.Sponsor{Name: line[0], KvK: line[1]})
	}
	return sponsors, nil
}

// ReadFound reads what the search command saved. No file means nothing yet.
func ReadFound(path string) ([]Found, error) {
	lines, err := readCSV(path)
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var found []Found
	for _, line := range lines {
		found = append(found, Found{
			Board:   board.Board{Sponsor: vacancy.Sponsor{Name: line[0], KvK: line[1]}, Kind: line[2], Slug: line[3]},
			Website: line[4],
			Proof:   line[5],
			Checked: line[6],
		})
	}
	return found, nil
}

// readCSV returns the lines of a file without the heading.
func readCSV(path string) ([][]string, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	lines, err := csv.NewReader(file).ReadAll()
	if err != nil || len(lines) == 0 {
		return nil, err
	}
	return lines[1:], nil
}

// SaveFound swaps in a new file, so stopping the search never breaks it.
func SaveFound(path string, found []Found) error {
	file, err := os.Create(path + ".new")
	if err != nil {
		return err
	}
	defer file.Close()
	out := csv.NewWriter(file)
	out.Write(foundColumns)
	for _, f := range found {
		out.Write([]string{f.Sponsor.Name, f.Sponsor.KvK, f.Kind, f.Slug, f.Website, f.Proof, f.Checked})
	}
	out.Flush()
	if err := out.Error(); err != nil {
		return err
	}
	if err := file.Close(); err != nil {
		return err
	}
	return os.Rename(path+".new", path)
}

// AllBoards adds the boards that the search command found to those you chose.
func AllBoards(chosen []board.Board, path string) ([]board.Board, error) {
	found, err := ReadFound(path)
	if err != nil {
		return nil, err
	}
	boards := slices.Clone(chosen)
	for _, f := range found {
		if f.Kind != "" {
			boards = append(boards, f.Board)
		}
	}
	return boards, nil
}
