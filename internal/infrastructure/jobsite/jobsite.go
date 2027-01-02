package jobsite

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

var readers = map[string]func(io.Reader, vacancy.Sponsor) ([]vacancy.Job, error){
	"greenhouse":      ParseGreenhouse,
	"recruitee":       ParseRecruitee,
	"ashby":           ParseAshby,
	"lever":           ParseLever,
	"smartrecruiters": ParseSmartRecruiters,
	"personio":        ParsePersonio,
	"teamtailor":      ParseTeamtailor,
	"hibob":           ParseHiBob,
	"bamboohr":        ParseBambooHR,
}

func day(t time.Time) time.Time {
	return t.UTC().Truncate(24 * time.Hour)
}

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

func Fetch(client *http.Client, board company.Board) ([]vacancy.Job, error) {
	if board.OnlyAnswersPeople() {
		return nil, company.ErrOnlyPeople
	}
	if board.Kind == "page" {
		return fetchPageJobs(client, board)
	}
	body, err := webpage.OpenWith(client, board.Address(), headerFor(board))
	if err != nil {
		return nil, err
	}
	defer body.Close()
	jobs, err := readers[board.Kind](body, board.Sponsor)
	if err != nil {
		return nil, err
	}
	return withFullLinks(jobs, board)
}

// HiBob wants the name of the company here too.
func headerFor(board company.Board) http.Header {
	if board.Kind == "hibob" {
		return http.Header{"Companyidentifier": {board.Slug}}
	}
	return nil
}

func withFullLinks(jobs []vacancy.Job, board company.Board) ([]vacancy.Job, error) {
	address, err := url.Parse(board.Address())
	if err != nil {
		return nil, err
	}
	for i, job := range jobs {
		if strings.HasPrefix(job.URL, "/") {
			jobs[i].URL = address.Scheme + "://" + address.Host + job.URL
		}
	}
	return jobs, nil
}

const boardsAtOnce = 50

type Sites struct{ Internet *http.Client }

func (s Sites) FetchAll(boards []company.Board) []company.Fetched {
	var wait sync.WaitGroup
	slots := make(chan struct{}, boardsAtOnce)
	results := make([]company.Fetched, len(boards))
	for i, board := range boards {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			jobs, err := Fetch(s.Internet, board)
			if err == nil && len(jobs) == 0 && board.Kind == "page" {
				jobs = hiddenJobs(s.Internet, board.Slug, board.Sponsor)
			}
			results[i] = company.Fetched{Board: board, Jobs: jobs, Err: err}
		})
	}
	wait.Wait()
	return results
}
