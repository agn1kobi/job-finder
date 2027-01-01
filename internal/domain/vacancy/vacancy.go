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
	FirstSeen time.Time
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
