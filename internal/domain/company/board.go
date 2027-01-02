package company

import (
	"errors"
	"fmt"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

// Board is where the jobs of a company are: its own page, or its part of a job site.
type Board struct {
	Sponsor vacancy.Sponsor
	Kind    string
	Slug    string
}

var addresses = map[string]string{
	"greenhouse":      "https://boards-api.greenhouse.io/v1/boards/%s/jobs",
	"recruitee":       "https://%s.recruitee.com/api/offers/",
	"ashby":           "https://api.ashbyhq.com/posting-api/job-board/%s",
	"lever":           "https://api.lever.co/v0/postings/%s?mode=json",
	"smartrecruiters": "https://api.smartrecruiters.com/v1/companies/%s/postings?country=nl&limit=100",
	"personio":        "https://%s.jobs.personio.de/xml",
	"teamtailor":      "https://%s/jobs.rss",
	"hibob":           "https://%s.careers.hibob.com/api/job-ad",
	"bamboohr":        "https://%s.bamboohr.com/careers/list",
	"workday":         "https://%s",
}

// ErrOnlyPeople is for Workday, which checks with every request that it is not a program that asks.
var ErrOnlyPeople = errors.New("this job site only answers people")

func (b Board) OnlyAnswersPeople() bool { return b.Kind == "workday" }

func (b Board) Address() string {
	if b.Kind == "page" {
		return b.Slug
	}
	return fmt.Sprintf(addresses[b.Kind], b.Slug)
}

// Fetched is what came out of reading a board: its jobs, or why that failed.
type Fetched struct {
	Board Board
	Jobs  []vacancy.Job
	Err   error
}

// KeepUnseen is how long a job stays open while its page cannot be read. On a page that
// can be read, a job that is gone is closed at once.
const KeepUnseen = 7 * 24 * time.Hour

func (f Fetched) MayMissJobs() bool { return f.Err != nil }
