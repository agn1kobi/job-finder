package application

import (
	"cmp"
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

func PickJobs(jobs []vacancy.Job, log []Entry, limit int) []vacancy.Job {
	picked := withoutSeen(bestFirst(jobs), log)
	return picked[:min(limit, len(picked))]
}

func bestFirst(jobs []vacancy.Job) []vacancy.Job {
	var fits []vacancy.Job
	for _, job := range jobs {
		if vacancy.LevelFits(job.Role, vacancy.TypeOf(job.Role)) {
			fits = append(fits, job)
		}
	}
	slices.SortStableFunc(fits, func(a, b vacancy.Job) int {
		return cmp.Or(
			cmp.Compare(vacancy.TypeOf(a.Role), vacancy.TypeOf(b.Role)),
			b.PostedOn.Compare(a.PostedOn),
			b.FirstSeen.Compare(a.FirstSeen),
		)
	})
	return fits
}

// A picked job counts as seen too, so that the same job is not added twice in one click.
func withoutSeen(jobs []vacancy.Job, log []Entry) (unseen []vacancy.Job) {
	seen := map[string][]Entry{} // by role, because comparing every job with every other is slow
	for _, entry := range log {
		role := vacancy.RoleKey(entry.Role)
		seen[role] = append(seen[role], entry)
	}
	for _, job := range jobs {
		role := vacancy.RoleKey(job.Role)
		if IsSeen(job, seen[role]) {
			continue
		}
		unseen = append(unseen, job)
		seen[role] = append(seen[role], Entry{Company: job.Company, Role: job.Role, Link: job.URL})
	}
	return unseen
}

const maxAge = 30 * 24 * time.Hour

func PickNew(jobs []vacancy.Job, log []Entry, limit int, now time.Time) []vacancy.Job {
	var recent []vacancy.Job

	for _, job := range PickJobs(jobs, log, len(jobs)) {
		if !job.PostedOn.IsZero() && now.Sub(job.PostedOn) <= maxAge {
			recent = append(recent, job)
		}
	}

	slices.SortStableFunc(recent, func(a, b vacancy.Job) int {
		return b.PostedOn.Compare(a.PostedOn)
	})

	return recent[:min(limit, len(recent))]
}

func PickUndated(jobs []vacancy.Job, log []Entry, limit int) []vacancy.Job {
	var undated []vacancy.Job
	for _, job := range PickJobs(jobs, log, len(jobs)) {
		if job.PostedOn.IsZero() {
			undated = append(undated, job)
		}
	}
	return undated[:min(limit, len(undated))]
}
