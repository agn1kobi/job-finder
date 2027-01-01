package search

import (
	"net/http"
	"regexp"
	"slices"
	"strings"
	"sync"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

const (
	maxProofPages   = 4
	guessesTogether = 6
)

// website is the home page of a company, and how we know that it is theirs: "kvk" or "name".
type website struct {
	home  *webpage.Page
	proof string
}

func findWebsite(client *http.Client, sponsor vacancy.Sponsor) *website {
	if home := findByName(client, sponsor); home != nil {
		return &website{home, "name"}
	}
	for hosts := range slices.Chunk(looseGuesses(sponsor.Name), guessesTogether) {
		if site := firstWithProof(client, homePages(client, hosts, isUsableFor(sponsor)), sponsor); site != nil {
			return site
		}
	}
	return nil
}

func firstWithProof(client *http.Client, homes []*webpage.Page, sponsor vacancy.Sponsor) *website {
	for _, home := range homes {
		if proof := proofOn(client, home, sponsor); proof != "" {
			return &website{home, proof}
		}
	}
	return nil
}

func isUsableFor(sponsor vacancy.Sponsor) func(*webpage.Page) bool {
	return func(page *webpage.Page) bool { return isUsable(page, sponsor) }
}

// homePages keeps the order of the hosts, because the first ones are the best guesses. It lets go of
// a page that is not wanted at once, because a page takes a lot of memory.
func homePages(client *http.Client, hosts []string, isWanted func(*webpage.Page) bool) []*webpage.Page {
	pages := make([]*webpage.Page, len(hosts))
	var wait sync.WaitGroup
	for i, host := range hosts {
		wait.Go(func() {
			if page := firstPage(client, "https://"+host, "https://www."+host); page != nil && isWanted(page) {
				pages[i] = page
			}
		})
	}
	wait.Wait()
	return slices.DeleteFunc(pages, func(page *webpage.Page) bool { return page == nil })
}

func findByName(client *http.Client, sponsor vacancy.Sponsor) *webpage.Page {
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

var generalWord = regexp.MustCompile(`^(services?|technology|technologies|tech|solutions?|engineering|software|management|logistics|sales|trading|holdings?|operations?|finance|investments?|group|groep|europe|european|emea|eu|nederland|netherlands|nl|international|global|benelux|digital|systems?|consulting|consultancy|research|development|innovation|products?|industries|industry|industrial|facilities|support|production|manufacturing|marketing|media|labs?|it|ict|the|branch|holland|amsterdam|rotterdam|eindhoven|utrecht|company|capital|partners|ii|and|en)$`)

// looseGuesses are addresses that can easily be of another company, so a site there needs proof.
func looseGuesses(company string) []string {
	words := strings.Fields(nameWords(company))
	hosts := hostsOf(siteNames(company), ".eu", ".io", ".ai", ".net", ".org")
	for end := len(words) - 1; end > 0 && generalWord.MatchString(words[end]); end-- {
		hosts = append(hosts, hostsOf(joined(words[:end]), ".nl", ".com", ".eu", ".io", ".ai", ".net")...)
	}
	if len(words) > 2 {
		hosts = append(hosts, hostsOf(joined(words[:2]), ".nl", ".com")...)
	}
	if len(words) > 1 && !generalWord.MatchString(words[0]) {
		hosts = append(hosts, hostsOf(words[:1], ".nl", ".com")...)
	}
	return unique(hosts)
}

func hostsOf(names []string, endings ...string) []string {
	var hosts []string
	for _, name := range names {
		for _, ending := range endings {
			if len(name) > 2 {
				hosts = append(hosts, name+ending)
			}
		}
	}
	return hosts
}

func unique(hosts []string) []string {
	var kept []string
	for _, host := range hosts {
		if !slices.Contains(kept, host) {
			kept = append(kept, host)
		}
	}
	return kept
}

func joined(words []string) []string {
	return []string{strings.Join(words, ""), strings.Join(words, "-")}
}

var companyPage = regexp.MustCompile(`(?i)contact|privacy|terms|voorwaarden|impressum|imprint|legal|about|over-ons|colofon`)

// proofOn looks for the KvK number, which most Dutch companies show at the bottom or on a page
// like "contact", and else for the full name.
func proofOn(client *http.Client, home *webpage.Page, sponsor vacancy.Sponsor) string {
	if showsKvK(home, sponsor) {
		return "kvk"
	}
	named := showsFullName(home, sponsor)
	for _, address := range companyPages(home) {
		page, err := webpage.Read(client, address)
		if err != nil {
			continue
		}
		if showsKvK(page, sponsor) {
			return "kvk"
		}
		named = named || showsFullName(page, sponsor)
	}
	if named {
		return "name"
	}
	return ""
}

func companyPages(home *webpage.Page) []string {
	var found []string
	for _, link := range home.Links {
		address := link.URL.String()
		if len(found) < maxProofPages && link.URL.Host == home.URL.Host && companyPage.MatchString(link.URL.Path) && !slices.Contains(found, address) {
			found = append(found, address)
		}
	}
	return found
}

func showsKvK(page *webpage.Page, sponsor vacancy.Sponsor) bool {
	if len(sponsor.KvK) != 8 {
		return false
	}
	return hasNumber(page.HTML, sponsor.KvK)
}

// hasNumber also finds 12 34 56 78 and 1234.5678. A pattern would do the same, but many times slower.
func hasNumber(text, number string) bool {
	for start := 0; start < len(text); start++ {
		next := strings.IndexByte(text[start:], number[0])
		if next < 0 {
			return false
		}
		start += next
		if (start == 0 || !isInWord(text[start-1])) && startsWithNumber(text[start:], number) {
			return true
		}
	}
	return false
}

func startsWithNumber(text, number string) bool {
	at := 0
	for i := range len(number) {
		if i > 0 && at < len(text) && (text[at] == ' ' || text[at] == '.') {
			at++
		}
		if at >= len(text) || text[at] != number[i] {
			return false
		}
		at++
	}
	return at == len(text) || !isInWord(text[at])
}

func isInWord(c byte) bool {
	return c == '_' || '0' <= c && c <= '9' || 'a' <= c && c <= 'z' || 'A' <= c && c <= 'Z'
}

// A name of one word is no proof, because it can be the name of many companies.
func showsFullName(page *webpage.Page, sponsor vacancy.Sponsor) bool {
	name := nameWords(sponsor.Name)
	return strings.Contains(name, " ") && strings.Contains(" "+vacancy.Words(page.Text)+" ", " "+name+" ")
}
