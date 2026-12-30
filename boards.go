package main

import (
	"encoding/csv"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"regexp"
	"strings"
	"sync"
	"time"
)

// Board is one company's job board. Kind says which website hosts it, and
// Slug is the company's name in that website's address.
type Board struct {
	Sponsor Sponsor
	Kind    string
	Slug    string
}

type boardKind struct {
	url   string // %s is the slug
	parse func(io.Reader, Sponsor) ([]Job, error)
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

var netherlands = regexp.MustCompile(`(?i)netherlands|nederland|amsterdam|rotterdam|utrecht|eindhoven|delft|the hague|den haag|veldhoven|enschede|leiden|nijmegen|maastricht|groningen|hilversum|breda|tilburg|den bosch|arnhem|haarlem`)

// InNetherlands looks at the location text, because boards write it freely.
func InNetherlands(job Job) bool {
	return netherlands.MatchString(job.Location)
}

func day(t time.Time) time.Time {
	return t.UTC().Truncate(24 * time.Hour)
}

// ParseGreenhouse reads the jobs on a Greenhouse board.
func ParseGreenhouse(body io.Reader, sponsor Sponsor) ([]Job, error) {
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
	var jobs []Job
	for _, j := range board.Jobs {
		jobs = append(jobs, Job{sponsor.Name, sponsor.KvK, j.Title, j.URL, j.Location.Name, day(j.Posted)})
	}
	return jobs, nil
}

// ParseRecruitee reads the jobs on a Recruitee board.
func ParseRecruitee(body io.Reader, sponsor Sponsor) ([]Job, error) {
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
	var jobs []Job
	for _, j := range board.Offers {
		posted, err := time.Parse("2006-01-02 15:04:05 MST", j.Posted)
		if err != nil {
			return nil, fmt.Errorf("date of %q: %w", j.Title, err)
		}
		jobs = append(jobs, Job{sponsor.Name, sponsor.KvK, j.Title, j.URL, j.Location, day(posted)})
	}
	return jobs, nil
}

// ParseAshby reads the jobs on an Ashby board. A job can have more locations.
func ParseAshby(body io.Reader, sponsor Sponsor) ([]Job, error) {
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
	var jobs []Job
	for _, j := range board.Jobs {
		places := []string{j.Location}
		for _, other := range j.Secondary {
			places = append(places, other.Location)
		}
		jobs = append(jobs, Job{sponsor.Name, sponsor.KvK, strings.TrimSpace(j.Title), j.URL, strings.Join(places, "; "), day(j.Posted)})
	}
	return jobs, nil
}

// ParseLever reads the jobs on a Lever board. Its dates are milliseconds
// since 1970.
func ParseLever(body io.Reader, sponsor Sponsor) ([]Job, error) {
	var postings []struct {
		Title      string `json:"text"`
		URL        string `json:"hostedUrl"`
		Categories struct{ Location string }
		Created    int64 `json:"createdAt"`
	}
	if err := json.NewDecoder(body).Decode(&postings); err != nil {
		return nil, err
	}
	var jobs []Job
	for _, j := range postings {
		jobs = append(jobs, Job{sponsor.Name, sponsor.KvK, j.Title, j.URL, j.Categories.Location, day(time.UnixMilli(j.Created))})
	}
	return jobs, nil
}

// ReadBoards reads the list of boards: company,kvk,board,slug.
func ReadBoards(path string) ([]Board, error) {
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
		boards = append(boards, Board{Sponsor{line[0], line[1]}, line[2], line[3]})
	}
	return boards, nil
}

// get asks for a page and gives an error for anything but 200 OK.
func get(client *http.Client, url string) (io.ReadCloser, error) {
	response, err := client.Get(url)
	if err != nil {
		return nil, err
	}
	if response.StatusCode != http.StatusOK {
		response.Body.Close()
		return nil, fmt.Errorf("%s: %s", url, response.Status)
	}
	return response.Body, nil
}

func fetchBoard(client *http.Client, board Board) ([]Job, error) {
	if board.Kind == "page" {
		return fetchPageJobs(client, board)
	}
	kind := boardKinds[board.Kind]
	body, err := get(client, fmt.Sprintf(kind.url, board.Slug))
	if err != nil {
		return nil, err
	}
	defer body.Close()
	return kind.parse(body, board.Sponsor)
}

const boardsAtOnce = 50

// FetchBoards reads many boards at the same time. One broken board does not
// stop the others: its error is returned next to the jobs that did load.
func FetchBoards(client *http.Client, boards []Board) ([]Job, []error) {
	var (
		wait  sync.WaitGroup
		slots = make(chan struct{}, boardsAtOnce)
		lock  sync.Mutex // guards jobs and errs: many goroutines add to them
		jobs  []Job
		errs  []error
	)
	for _, board := range boards {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			found, err := fetchBoard(client, board)
			lock.Lock()
			defer lock.Unlock()
			if err != nil {
				errs = append(errs, fmt.Errorf("%s: %w", board.Sponsor.Name, err))
				return
			}
			jobs = append(jobs, found...)
		})
	}
	wait.Wait()
	return jobs, errs
}
