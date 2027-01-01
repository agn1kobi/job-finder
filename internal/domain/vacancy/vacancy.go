package vacancy

import "time"

type Sponsor struct {
	ID   string
	Name string
	KvK  string
}

type Job struct {
	ID        string
	CompanyID string
	Company   string
	KvK       string
	Role      string
	URL       string
	Location  string
	PostedOn  time.Time // zero when the website does not say

	FirstSeen        time.Time
	CompanyFirstSeen time.Time // when any job of this company was seen first
}

// NewSince is zero when that is not known: a job without a date that was already there when the page was
// read for the first time can have any age.
func (j Job) NewSince() time.Time {
	if j.PostedOn.IsZero() && j.FirstSeen.After(j.CompanyFirstSeen) {
		return j.FirstSeen
	}
	return j.PostedOn
}

// RoleType is in the order in which jobs are suggested.
type RoleType int

const (
	Software RoleType = iota + 1
	FrontendDevOps
	Data
	Embedded
	NearSoftware
	PLCScada
	Other
)
