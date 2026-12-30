package main

import (
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"

	"github.com/PuerkitoBio/goquery"
	"golang.org/x/net/html"
)

// Page is a web page that was read.
type Page struct {
	URL  *url.URL // after redirects
	HTML string
	Doc  *goquery.Document
}

const maxPage = 3 << 20 // 3 MB: more than any normal page

// getPage reads a web page. Many websites refuse programs that do not say
// what they are, so it sends a name.
func getPage(client *http.Client, address string) (*Page, error) {
	request, err := http.NewRequest(http.MethodGet, address, nil)
	if err != nil {
		return nil, err
	}
	request.Header.Set("User-Agent", "Mozilla/5.0 (compatible; job-finder)")
	response, err := client.Do(request)
	if err != nil {
		return nil, err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("%s: %s", address, response.Status)
	}
	content, err := io.ReadAll(io.LimitReader(response.Body, maxPage))
	if err != nil {
		return nil, err
	}
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(string(content)))
	if err != nil {
		return nil, err
	}
	return &Page{response.Request.URL, string(content), doc}, nil
}

// webLink is a link on a page, with its full address.
type webLink struct {
	URL  *url.URL
	Text string
	Node *goquery.Selection
}

func (page *Page) links() []webLink {
	var links []webLink
	page.Doc.Find("a[href]").Each(func(_ int, node *goquery.Selection) {
		address, err := page.URL.Parse(strings.TrimSpace(node.AttrOr("href", "")))
		if err != nil || (address.Scheme != "http" && address.Scheme != "https") {
			return
		}
		address.Fragment = ""
		links = append(links, webLink{address, clean(node), node})
	})
	return links
}

// clean returns the text with single spaces, also between the elements:
// "<b>Engineer</b><i>Utrecht</i>" must not become "EngineerUtrecht".
func clean(selection *goquery.Selection) string {
	var parts []string
	for _, node := range selection.Nodes {
		for child := range node.Descendants() {
			if child.Type == html.TextNode {
				parts = append(parts, strings.Fields(child.Data)...)
			}
		}
	}
	return strings.Join(parts, " ")
}

// once turns "Developer Developer Developer" into "Developer". Some websites
// repeat a title to animate it.
func once(text string) string {
	parts := strings.Fields(text)
	for size := 1; size <= len(parts)/2; size++ {
		first := strings.Join(parts[:size], " ")
		if len(parts)%size == 0 && strings.Repeat(first+" ", len(parts)/size) == text+" " {
			return first
		}
	}
	return text
}

// A company that sells software has links such as "Software" and "For
// developers". Only a link that names a person's job is a job.
var jobTitle = regexp.MustCompile(`(?i)(engineer|developer|ontwikkelaar|programmeur|programmer|administrator|beheerder|specialist|consultant|tester)\b`)

var closedJob = regexp.MustCompile(`(?i)gearchiveerd|archived|vervuld|position (is )?(filled|closed)`)

// jobsOnPage finds the links to technical jobs on a company's own page. Such
// a page gives no date, so PostedOn stays empty.
func jobsOnPage(page *Page, sponsor Sponsor) []Job {
	var jobs []Job
	seen := map[string]bool{page.URL.String(): true} // a link to the page itself is no job
	for _, link := range page.links() {
		title, around := titleOf(link)
		address := link.URL.String()
		if seen[address] || seen[title] || len(title) > 100 || !jobTitle.MatchString(title) || !IsWanted(title) || closedJob.MatchString(around) {
			continue
		}
		seen[address], seen[title] = true, true
		jobs = append(jobs, Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: title, URL: address, Location: placeOf(page, around)})
	}
	return jobs
}

// placeOf looks for a Dutch place in the text around a job. Dutch websites
// often leave out the country, so an address that ends in .nl counts too.
func placeOf(page *Page, around string) string {
	place := netherlands.FindString(around)
	if place == "" && strings.HasSuffix(page.URL.Hostname(), ".nl") {
		return "Netherlands"
	}
	return place
}

// titleOf returns the job title that belongs to a link, and the text around
// it, which often names the city. The link can be a whole card with a heading
// inside, or only the words "Read more" below a heading.
func titleOf(link webLink) (title, around string) {
	const headings = "h1, h2, h3, h4, h5"
	card := link.Node.Closest("li, article, tr")
	around = link.Text
	if text := clean(card); text != "" && len(text) < 400 {
		around = text
	}
	if heading := clean(link.Node.Find(headings).First()); heading != "" {
		return once(heading), around
	}
	if !jobTitle.MatchString(link.Text) && card.Find("a[href]").Length() == 1 {
		return once(clean(card.Find(headings).First())), around
	}
	return once(link.Text), around
}

// fetchPageJobs reads a careers page that the search command found.
func fetchPageJobs(client *http.Client, board Board) ([]Job, error) {
	page, err := getPage(client, board.Slug)
	if err != nil {
		return nil, err
	}
	return jobsOnPage(page, board.Sponsor), nil
}
