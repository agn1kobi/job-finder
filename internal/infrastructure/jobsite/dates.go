package jobsite

import (
	"slices"
	"sync"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

// ReadDates leaves out the jobs of which the page cannot be read now.
func (s Sites) ReadDates(jobs []vacancy.Job) []vacancy.Job {
	var wait sync.WaitGroup
	slots := make(chan struct{}, boardsAtOnce)
	read := make([]bool, len(jobs))
	jobs = slices.Clone(jobs)
	for i := range jobs {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			if page, err := webpage.Read(s.Internet, jobs[i].URL); err == nil {
				jobs[i].PostedOn, read[i] = webpage.PostedOn(page), true
			}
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
