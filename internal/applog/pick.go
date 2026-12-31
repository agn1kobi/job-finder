package applog

import (
	"cmp"
	"math/rand/v2"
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

// CompanyJobs is a company and how many open jobs it has.
type CompanyJobs struct {
	Sponsor  vacancy.Sponsor
	OpenJobs int
}

// PickCompany picks one company at random. A company with 30 open jobs is
// picked 3 times as often as one with 10, and one with 0 is never picked.
//
// Think of every open job as one lottery ticket: draw a ticket, then walk
// along the companies until you reach the one that holds it.
func PickCompany(companies []CompanyJobs, random *rand.Rand) vacancy.Sponsor {
	total := 0
	for _, company := range companies {
		total += company.OpenJobs
	}
	if total == 0 {
		return vacancy.Sponsor{}
	}
	ticket := random.IntN(total)
	for _, company := range companies {
		if ticket < company.OpenJobs {
			return company.Sponsor
		}
		ticket -= company.OpenJobs
	}
	return vacancy.Sponsor{} // never reached: the ticket is always below the total
}
