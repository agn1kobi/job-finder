package board

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"strings"
	"time"

	"github.com/agn1kobi/job-finder/internal/vacancy"
)

// The job sites that the search command can find, next to those in board.go.

// ParseSmartRecruiters reads a SmartRecruiters board. The address already
// asks for jobs in the Netherlands only, at most 100.
func ParseSmartRecruiters(body io.Reader, sponsor vacancy.Sponsor) ([]vacancy.Job, error) {
	var board struct {
		Content []struct {
			ID       string
			Name     string
			Released time.Time `json:"releasedDate"`
			Location struct {
				Full string `json:"fullLocation"`
			}
			Company struct{ Identifier string }
		}
	}
	if err := json.NewDecoder(body).Decode(&board); err != nil {
		return nil, err
	}
	var jobs []vacancy.Job
	for _, j := range board.Content {
		link := "https://jobs.smartrecruiters.com/" + j.Company.Identifier + "/" + j.ID
		jobs = append(jobs, vacancy.Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: j.Name, URL: link, Location: j.Location.Full, PostedOn: day(j.Released)})
	}
	return jobs, nil
}

// ParsePersonio reads the XML list of a Personio board.
func ParsePersonio(body io.Reader, sponsor vacancy.Sponsor) ([]vacancy.Job, error) {
	var board struct {
		Positions []struct {
			Name    string    `xml:"name"`
			Office  string    `xml:"office"`
			Others  []string  `xml:"additionalOffices>office"`
			Created time.Time `xml:"createdAt"`
			URL     string    `xml:"applyUrl"`
		} `xml:"position"`
	}
	if err := xml.NewDecoder(body).Decode(&board); err != nil {
		return nil, err
	}
	var jobs []vacancy.Job
	for _, j := range board.Positions {
		places := append([]string{j.Office}, j.Others...)
		jobs = append(jobs, vacancy.Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: j.Name, URL: j.URL, Location: strings.Join(places, "; "), PostedOn: day(j.Created)})
	}
	return jobs, nil
}

// ParseTeamtailor reads the RSS list of a Teamtailor board.
func ParseTeamtailor(body io.Reader, sponsor vacancy.Sponsor) ([]vacancy.Job, error) {
	var board struct {
		Items []struct {
			Title  string `xml:"title"`
			URL    string `xml:"link"`
			Posted string `xml:"pubDate"`
			Places []struct {
				City    string `xml:"city"`
				Country string `xml:"country"`
			} `xml:"locations>location"`
		} `xml:"channel>item"`
	}
	if err := xml.NewDecoder(body).Decode(&board); err != nil {
		return nil, err
	}
	var jobs []vacancy.Job
	for _, j := range board.Items {
		posted, err := time.Parse(time.RFC1123Z, j.Posted)
		if err != nil {
			return nil, err
		}
		var places []string
		for _, place := range j.Places {
			places = append(places, place.City+", "+place.Country)
		}
		jobs = append(jobs, vacancy.Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: j.Title, URL: j.URL, Location: strings.Join(places, "; "), PostedOn: day(posted)})
	}
	return jobs, nil
}
