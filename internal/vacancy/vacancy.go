package vacancy

import "time"

type Sponsor struct {
	ID   int64
	Name string
	KvK  string
}

type Job struct {
	ID        int64
	CompanyID int64
	Company   string
	KvK       string
	Role      string
	URL       string
	Location  string
	PostedOn  time.Time
}

type RoleType int

const (
	Software RoleType = iota + 1
	FrontendDevOps
	Data
	Embedded
	PLCScada
	Other
)
