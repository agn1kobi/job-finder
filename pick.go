package main

import "math/rand/v2"

// PickJobs is step 4. It returns at most limit jobs that are not in the log
// and whose level fits. Newest first. On the same day, the better RoleType comes first.
func PickJobs(jobs []Job, log []LogEntry, limit int) []Job {
	return nil // not solved yet
}

// CompanyJobs is a company and how many open jobs it has.
type CompanyJobs struct {
	Sponsor  Sponsor
	OpenJobs int
}

// PickCompany is step 5. It picks one company at random.
// A company with 30 open jobs is picked 3 times as often as one with 10.
// A company with 0 open jobs is never picked.
func PickCompany(companies []CompanyJobs, random *rand.Rand) Sponsor {
	return Sponsor{} // not solved yet
}
