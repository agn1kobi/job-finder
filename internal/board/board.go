// Package board reads the jobs on job sites and on companies' own careers pages.
package board

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/agn1kobi/job-finder/internal/vacancy"
	"github.com/agn1kobi/job-finder/internal/webpage"
)

// Board is one company's job board. Kind says which website hosts it, and
// Slug is the company's name in that website's address.
type Board struct {
	Sponsor vacancy.Sponsor
	Kind    string
	Slug    string
}

type boardKind struct {
	url   string // %s is the slug
	parse func(io.Reader, vacancy.Sponsor) ([]vacancy.Job, error)
}

var boardKinds = map[string]boardKind{
	"greenhouse": {"https://boards-api.greenhouse.io/v1/boards/%s/jobs", ParseGreenhouse},
	"recruitee":  {"https://%s.recruitee.com/api/offers/", ParseRecruitee},
	"ashby":      {"https://api.ashbyhq.com/posting-api/job-board/%s", ParseAshby},
	"lever":      {"https://api.lever.co/v0/postings/%s?mode=json", ParseLever},

	"smartrecruiters": {"https://api.smartrecruiters.com/v1/companies/%s/postings?country=nl&limit=100", ParseSmartRecruiters},
	"personio":        {"https://%s.jobs.personio.de/xml", ParsePersonio},
	"teamtailor":      {"https://%s/jobs.rss", ParseTeamtailor}, // the slug is the whole host name
}

func day(t time.Time) time.Time {
	return t.UTC().Truncate(24 * time.Hour)
}

// ParseGreenhouse reads the jobs on a Greenhouse board.
func ParseGreenhouse(body io.Reader, sponsor vacancy.Sponsor) ([]vacancy.Job, error) {
	var board struct {
		Jobs []struct {
			Title    string
			URL      string `json:"absolute_url"`
			Location struct{ Name string }
			Posted   time.Time `json:"first_published"`
		}
	}
	if err := json.NewDecoder(body).Decode(&board); err != nil {
		return nil, err
	}
	var jobs []vacancy.Job
	for _, j := range board.Jobs {
		jobs = append(jobs, vacancy.Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: j.Title, URL: j.URL, Location: j.Location.Name, PostedOn: day(j.Posted)})
	}
	return jobs, nil
}

// ParseRecruitee reads the jobs on a Recruitee board.
func ParseRecruitee(body io.Reader, sponsor vacancy.Sponsor) ([]vacancy.Job, error) {
	var board struct {
		Offers []struct {
			Title    string
			URL      string `json:"careers_url"`
			Location string
			Posted   string `json:"published_at"`
		}
	}
	if err := json.NewDecoder(body).Decode(&board); err != nil {
		return nil, err
	}
	var jobs []vacancy.Job
	for _, j := range board.Offers {
		posted, err := time.Parse("2006-01-02 15:04:05 MST", j.Posted)
		if err != nil {
			return nil, fmt.Errorf("date of %q: %w", j.Title, err)
		}
		jobs = append(jobs, vacancy.Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: j.Title, URL: j.URL, Location: j.Location, PostedOn: day(posted)})
	}
	return jobs, nil
}

// ParseAshby reads the jobs on an Ashby board. A job can have more locations.
func ParseAshby(body io.Reader, sponsor vacancy.Sponsor) ([]vacancy.Job, error) {
	var board struct {
		Jobs []struct {
			Title     string
			URL       string `json:"jobUrl"`
			Location  string
			Secondary []struct{ Location string } `json:"secondaryLocations"`
			Posted    time.Time                   `json:"publishedAt"`
		}
	}
	if err := json.NewDecoder(body).Decode(&board); err != nil {
		return nil, err
	}
	var jobs []vacancy.Job
	for _, j := range board.Jobs {
		places := []string{j.Location}
		for _, other := range j.Secondary {
			places = append(places, other.Location)
		}
		jobs = append(jobs, vacancy.Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: strings.TrimSpace(j.Title), URL: j.URL, Location: strings.Join(places, "; "), PostedOn: day(j.Posted)})
	}
	return jobs, nil
}

// ParseLever reads the jobs on a Lever board. Its dates are milliseconds
// since 1970.
func ParseLever(body io.Reader, sponsor vacancy.Sponsor) ([]vacancy.Job, error) {
	var postings []struct {
		Title      string `json:"text"`
		URL        string `json:"hostedUrl"`
		Categories struct{ Location string }
		Created    int64 `json:"createdAt"`
	}
	if err := json.NewDecoder(body).Decode(&postings); err != nil {
		return nil, err
	}
	var jobs []vacancy.Job
	for _, j := range postings {
		jobs = append(jobs, vacancy.Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: j.Title, URL: j.URL, Location: j.Categories.Location, PostedOn: day(time.UnixMilli(j.Created))})
	}
	return jobs, nil
}

// ReadList reads the list of boards: company,kvk,board,slug.
func ReadList(path string) ([]Board, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	lines, err := csv.NewReader(file).ReadAll()
	if err != nil {
		return nil, err
	}
	var boards []Board
	for i, line := range lines {
		if i == 0 {
			continue // heading
		}
		if _, known := boardKinds[line[2]]; !known {
			return nil, fmt.Errorf("%s: unknown board %q for %s", path, line[2], line[0])
		}
		boards = append(boards, Board{Sponsor: vacancy.Sponsor{Name: line[0], KvK: line[1]}, Kind: line[2], Slug: line[3]})
	}
	return boards, nil
}

// Address is where we read the jobs of this board.
func (b Board) Address() string {
	if b.Kind == "page" {
		return b.Slug
	}
	return fmt.Sprintf(boardKinds[b.Kind].url, b.Slug)
}

func Fetch(client *http.Client, board Board) ([]vacancy.Job, error) {
	if board.Kind == "page" {
		return fetchPageJobs(client, board)
	}
	kind := boardKinds[board.Kind]
	body, err := webpage.Open(client, board.Address())
	if err != nil {
		return nil, err
	}
	defer body.Close()
	return kind.parse(body, board.Sponsor)
}

const boardsAtOnce = 50

// Result is what reading one board gave: its jobs, or an error.
type Result struct {
	Board Board
	Jobs  []vacancy.Job
	Err   error
}

// FetchAll reads many boards at the same time. One broken board does not
// stop the others: its result has the error.
func FetchAll(client *http.Client, boards []Board) []Result {
	var wait sync.WaitGroup
	slots := make(chan struct{}, boardsAtOnce)
	results := make([]Result, len(boards))
	for i, board := range boards {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			jobs, err := Fetch(client, board)
			results[i] = Result{Board: board, Jobs: jobs, Err: err}
		})
	}
	wait.Wait()
	return results
}
