package applog

import (
	"cmp"
	"slices"

	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func PickJobs(jobs []vacancy.Job, log []Entry, limit int) []vacancy.Job {
	var picked []vacancy.Job
	for _, job := range jobs {
		if vacancy.LevelFits(job.Role, vacancy.TypeOf(job.Role)) && !IsSeen(job, log) {
			picked = append(picked, job)
		}
	}
	slices.SortStableFunc(picked, func(a, b vacancy.Job) int {
		return cmp.Or(
			cmp.Compare(vacancy.TypeOf(a.Role), vacancy.TypeOf(b.Role)),
			b.PostedOn.Compare(a.PostedOn),
		)
	})
	return picked[:min(limit, len(picked))]
}

func PickMixed(jobs []vacancy.Job, log []Entry, limit int) []vacancy.Job {
	var dated, undated []vacancy.Job
	for _, job := range PickJobs(jobs, log, len(jobs)) {
		if job.PostedOn.IsZero() {
			undated = append(undated, job)
		} else {
			dated = append(dated, job)
		}
	}
	room := min(limit/3, len(undated))
	dated = dated[:min(limit-room, len(dated))]
	return append(dated, undated[:min(limit-len(dated), len(undated))]...)
}
