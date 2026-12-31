package applog

import (
	"cmp"
	"slices"

	"github.com/agn1kobi/job-finder/internal/vacancy"
)

// PickJobs returns at most limit jobs that are not in the log and whose level
// fits. Newest first. On the same day, the better RoleType comes first.
func PickJobs(jobs []vacancy.Job, log []Entry, limit int) []vacancy.Job {
	var picked []vacancy.Job
	for _, job := range jobs {
		if vacancy.LevelFits(job.Role, vacancy.TypeOf(job.Role)) && !IsSeen(job, log) {
			picked = append(picked, job)
		}
	}
	slices.SortStableFunc(picked, func(a, b vacancy.Job) int {
		return cmp.Or(
			b.PostedOn.Compare(a.PostedOn), // b first: newest on top
			cmp.Compare(vacancy.TypeOf(a.Role), vacancy.TypeOf(b.Role)),
		)
	})
	return picked[:min(limit, len(picked))]
}

// PickMixed is PickJobs with room for jobs without a date. Those come from
// companies' own pages and sort last, so without this they would never show.
// They get a third of the list, or more when there are few others.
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
