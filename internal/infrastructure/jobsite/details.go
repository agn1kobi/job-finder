package jobsite

import (
	"net/url"
	"slices"
	"sync"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

// One company can have many jobs, and its website can refuse a program that asks for all of them at once.
const pagesAtOnce = 5

// ReadDetails gets the date of each job, and its place when that is not known, from the page of the job. It
// leaves out the jobs of which the page cannot be read now.
func (s Sites) ReadDetails(jobs []vacancy.Job) []vacancy.Job {
	var wait sync.WaitGroup
	slots, turns := make(chan struct{}, boardsAtOnce), turnsPerWebsite(jobs)
	read := make([]bool, len(jobs))
	jobs = slices.Clone(jobs)
	for i := range jobs {
		turn := turns[websiteOf(jobs[i])]
		wait.Go(func() {
			turn <- struct{}{}
			slots <- struct{}{}
			defer func() { <-slots; <-turn }()
			read[i] = s.readDetails(&jobs[i])
		})
	}
	wait.Wait()
	var found []vacancy.Job
	for i, job := range jobs {
		if read[i] {
			found = append(found, job)
		}
	}
	return found
}

func (s Sites) readDetails(job *vacancy.Job) bool {
	page, err := webpage.Read(s.Internet, job.URL)
	if err != nil {
		return false
	}
	job.PostedOn = webpage.PostedOn(page)
	if job.Location == "" {
		job.Location = webpage.PlaceOf(page)
	}
	return true
}

func turnsPerWebsite(jobs []vacancy.Job) map[string]chan struct{} {
	turns := map[string]chan struct{}{}
	for _, job := range jobs {
		if site := websiteOf(job); turns[site] == nil {
			turns[site] = make(chan struct{}, pagesAtOnce)
		}
	}
	return turns
}

func websiteOf(job vacancy.Job) string {
	address, err := url.Parse(job.URL)
	if err != nil {
		return ""
	}
	return address.Hostname()
}
