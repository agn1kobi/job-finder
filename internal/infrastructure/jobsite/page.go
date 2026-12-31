package jobsite

import (
	"net/http"
	"regexp"
	"strings"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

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

var jobTitle = regexp.MustCompile(`(?i)(engineer|developer|ontwikkelaar|programmeur|programmer|administrator|beheerder|specialist|consultant|tester)\b`)

var closedJob = regexp.MustCompile(`(?i)gearchiveerd|archived|vervuld|position (is )?(filled|closed)`)

func JobsOnPage(page *webpage.Page, sponsor vacancy.Sponsor) []vacancy.Job {
	var jobs []vacancy.Job
	seen := map[string]bool{page.URL.String(): true}
	for _, link := range page.Links() {
		title, around := titleOf(link)
		address := link.URL.String()
		if seen[address] || seen[title] || len(title) > 100 || !jobTitle.MatchString(title) || !vacancy.IsWanted(title) || closedJob.MatchString(around) {
			continue
		}
		seen[address], seen[title] = true, true
		jobs = append(jobs, vacancy.Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: title, URL: address, Location: placeOf(page, around)})
	}
	return jobs
}

func placeOf(page *webpage.Page, around string) string {
	place := vacancy.DutchPlace(around)
	if place == "" && strings.HasSuffix(page.URL.Hostname(), ".nl") {
		return "Netherlands"
	}
	return place
}

func titleOf(link webpage.Link) (title, around string) {
	const headings = "h1, h2, h3, h4, h5"
	card := link.Node.Closest("li, article, tr")
	around = link.Text
	if text := webpage.Clean(card); text != "" && len(text) < 400 {
		around = text
	}
	if heading := webpage.Clean(link.Node.Find(headings).First()); heading != "" {
		return once(heading), around
	}
	if !jobTitle.MatchString(link.Text) && card.Find("a[href]").Length() == 1 {
		return once(webpage.Clean(card.Find(headings).First())), around
	}
	return once(link.Text), around
}

func fetchPageJobs(client *http.Client, board company.Board) ([]vacancy.Job, error) {
	page, err := webpage.Read(client, board.Slug)
	if err != nil {
		return nil, err
	}
	return JobsOnPage(page, board.Sponsor), nil
}
