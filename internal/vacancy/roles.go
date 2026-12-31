package vacancy

import (
	"regexp"
)

// The first pattern that matches wins, so the specific kinds come before
// Software: "Embedded Software Engineer" must become Embedded.
var roleTypes = []struct {
	kind    RoleType
	pattern *regexp.Regexp
}{
	{PLCScada, regexp.MustCompile(`(?i)\bplc\b|scada|controls? engineer|automation engineer|mechatronic|robot`)},
	{Embedded, regexp.MustCompile(`(?i)embedded|firmware|\blinux\b|\bfpga\b`)},
	{Data, regexp.MustCompile(`(?i)data (platform )?engineer|analytics engineer|\betl\b`)},
	{FrontendDevOps, regexp.MustCompile(`(?i)front.?end|devops|\bsre\b|site reliability|(platform|cloud|infrastructure) engineer`)},
	{Software, regexp.MustCompile(`(?i)software|developer|full.?stack|back.?end|programmer|(product|ai|machine learning|ml|forward deployed|integration|qa|test) engineer`)},
}

var (
	senior = regexp.MustCompile(`(?i)\b(senior|sr)\b`)
	medior = regexp.MustCompile(`(?i)\b(medior|mid|mid.?level)\b`)

	// Titles above or outside the search, whatever the kind of role.
	tooFar = regexp.MustCompile(`(?i)\b(staff|principal|lead|head|director|manager|vp|architect|intern|internship|stage|working student|recruiter|sales|account|cnc)\b`)

	// The only titles without a kind that are still worth showing.
	technical = regexp.MustCompile(`(?i)technical (support|specialist|consultant)|(support|solutions|application|implementation) engineer|system administrator|\bit (engineer|specialist|support)`)
)

// TypeOf returns the kind of role for a job title, or Other when nothing fits.
func TypeOf(title string) RoleType {
	for _, role := range roleTypes {
		if role.pattern.MatchString(title) {
			return role.kind
		}
	}
	return Other
}

// LevelFits is true when the level in the title fits the kind of role:
//
//	Software, PLCScada and Other: any level
//	FrontendDevOps: no medior and no senior
//	Data and Embedded: no senior
//
// A title that names no level always fits.
func LevelFits(title string, kind RoleType) bool {
	switch kind {
	case FrontendDevOps:
		return !senior.MatchString(title) && !medior.MatchString(title)
	case Data, Embedded:
		return !senior.MatchString(title)
	}
	return true
}

// IsWanted is true for technical roles. Job boards also list sales, HR and
// management jobs, and TypeOf calls all of those Other.
func IsWanted(title string) bool {
	if tooFar.MatchString(title) {
		return false
	}
	return LooksTechnical(title)
}

// LooksTechnical is true for any technical title, also above the level to look for.
func LooksTechnical(title string) bool {
	return TypeOf(title) != Other || technical.MatchString(title)
}
