package jobsite

import (
	"encoding/json"
	"encoding/xml"
	"io"
	"slices"
	"strings"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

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

// ParseHiBob gives links without the address of the company, because the answer does not have it.
func ParseHiBob(body io.Reader, sponsor vacancy.Sponsor) ([]vacancy.Job, error) {
	var board struct {
		Jobs []struct {
			ID      string
			Title   string
			Site    string
			Country string
			Posted  time.Time `json:"publishedAt"`
		} `json:"jobAdDetails"`
	}
	if err := json.NewDecoder(body).Decode(&board); err != nil {
		return nil, err
	}
	var jobs []vacancy.Job
	for _, j := range board.Jobs {
		jobs = append(jobs, vacancy.Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: j.Title, URL: "/jobs/" + j.ID, Location: place(j.Site, j.Country), PostedOn: day(j.Posted)})
	}
	return jobs, nil
}

// ParseBambooHR gives links without the address of the company. This site does not say when a job was posted.
func ParseBambooHR(body io.Reader, sponsor vacancy.Sponsor) ([]vacancy.Job, error) {
	var board struct {
		Jobs []struct {
			ID    string
			Title string                         `json:"jobOpeningName"`
			Own   struct{ City, State string }   `json:"location"`
			Other struct{ City, Country string } `json:"atsLocation"`
		} `json:"result"`
	}
	if err := json.NewDecoder(body).Decode(&board); err != nil {
		return nil, err
	}
	var jobs []vacancy.Job
	for _, j := range board.Jobs {
		jobs = append(jobs, vacancy.Job{Company: sponsor.Name, KvK: sponsor.KvK, Role: j.Title, URL: "/careers/" + j.ID, Location: place(j.Own.City, j.Own.State, j.Other.City, j.Other.Country)})
	}
	return jobs, nil
}

func place(parts ...string) string {
	return strings.Join(slices.DeleteFunc(parts, func(part string) bool { return part == "" }), ", ")
}
