// Package vacancy knows what a job is, and which jobs and places fit the
// search. It has no files and no network, so everything else can use it.
package vacancy

import "time"

// Sponsor is one company on the IND register.
// KvK is text because the number can start with a 0.
type Sponsor struct {
	Name string
	KvK  string
}

// Job is one open role at a company.
type Job struct {
	Company  string
	KvK      string
	Role     string
	URL      string
	Location string
	PostedOn time.Time // the day only: midnight UTC
}

// RoleType is a kind of role to look for. A lower number is a better match.
type RoleType int

const (
	Software RoleType = iota + 1
	FrontendDevOps
	Data
	Embedded
	PLCScada
	Other
)
