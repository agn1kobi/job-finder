package jobsite

import (
	"cmp"
	"net/http"
	"net/url"
	"path"
	"regexp"
	"slices"
	"strings"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

const (
	maxSitemaps   = 4
	maxHiddenJobs = 8
	aYear         = 365 * 24 * time.Hour
	// The place of a job is near its title. Further down are the offices of the company.
	nearTitle = 800
)

var (
	sitemapLine = regexp.MustCompile(`(?im)^\s*sitemap:\s*(https?://\S+)`)
	onlyDigits  = regexp.MustCompile(`^\d+$`)
	aboutJobs   = regexp.MustCompile(`(?i)career|carri[eè]re|vacatur|vacanc|\bjobs?\b|werken|position|opening`)
)

// hiddenJobs is for a jobs page that shows nothing, because it needs JavaScript. Many of those
// websites still have a list of all their pages, for search engines.
func hiddenJobs(client *http.Client, jobsPage string, sponsor vacancy.Sponsor) []vacancy.Job {
	home, err := url.Parse(jobsPage)
	if err != nil {
		return nil
	}
	var jobs []vacancy.Job
	for _, address := range jobAddresses(client, home) {
		page, err := webpage.Read(client, address)
		if err != nil {
			continue
		}
		if job, ok := jobAt(page, sponsor); ok {
			jobs = append(jobs, job)
		}
	}
	return jobs
}

func jobAt(page *webpage.Page, sponsor vacancy.Sponsor) (job vacancy.Job, ok bool) {
	title := once(page.Heading)
	if !isJob(title) || closedJob.MatchString(page.Text) {
		return job, false
	}
	_, after, _ := strings.Cut(page.Text, page.Heading)
	around := title + " " + after[:min(len(after), nearTitle)]
	return vacancy.Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: title, URL: page.URL.String(), Location: cmp.Or(placeOf(page, around), placeIn(page.URL.Path))}, true
}

func jobAddresses(client *http.Client, home *url.URL) []string {
	var found []string
	queue := sitemapsOf(client, home)
	for tried := 0; len(queue) > 0 && tried < maxSitemaps; tried++ {
		entries, err := webpage.ReadSitemap(client, queue[0])
		queue = queue[1:]
		if err != nil {
			continue
		}
		for _, entry := range entries {
			switch {
			case entry.IsSitemap:
				queue = append(queue, entry.Address)
			case isJobAddress(entry, home):
				found = append(found, entry.Address)
			}
		}
		jobsFirst(queue)
	}
	dutchFirst(found)
	return found[:min(len(found), maxHiddenJobs)]
}

// dutchFirst is for the website of a company with jobs in many countries.
func dutchFirst(addresses []string) {
	firstWhere(addresses, func(address string) bool { return placeIn(address) != "" })
}

func placeIn(address string) string {
	return vacancy.DutchPlace(spaced(address))
}

func spaced(address string) string {
	return strings.NewReplacer("-", " ", "_", " ").Replace(address)
}

func sitemapsOf(client *http.Client, home *url.URL) []string {
	root := home.Scheme + "://" + home.Host
	robots, err := webpage.Read(client, root+"/robots.txt")
	if err == nil {
		if lines := sitemapLine.FindAllStringSubmatch(robots.HTML, maxSitemaps); len(lines) > 0 {
			var found []string
			for _, line := range lines {
				found = append(found, line[1])
			}
			jobsFirst(found)
			return found
		}
	}
	return []string{root + "/sitemap.xml"}
}

func jobsFirst(sitemaps []string) {
	firstWhere(sitemaps, aboutJobs.MatchString)
}

func firstWhere(addresses []string, isFirst func(string) bool) {
	rank := func(address string) int {
		if isFirst(address) {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(addresses, func(a, b string) int { return cmp.Compare(rank(a), rank(b)) })
}

// isJobAddress finds /vacancies/backend-developer, but not /blog/backend-developer. SuccessFactors puts a
// number behind it: /job/Utrecht-Backend-Developer/123456.
func isJobAddress(entry webpage.Entry, home *url.URL) bool {
	address, err := url.Parse(entry.Address)
	if err != nil || address.Host != home.Host || !entry.Changed.IsZero() && time.Since(entry.Changed) > aYear {
		return false
	}
	folder, name := path.Split(strings.TrimSuffix(address.Path, "/"))
	if onlyDigits.MatchString(name) {
		folder, name = path.Split(strings.TrimSuffix(folder, "/"))
	}
	return aboutJobs.MatchString(address.Host+folder) && isJob(spaced(name))
}

func isJob(title string) bool {
	return len(title) <= 100 && jobTitle.MatchString(title) && vacancy.IsWanted(title)
}
