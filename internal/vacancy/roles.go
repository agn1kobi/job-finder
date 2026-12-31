package vacancy

import (
	"regexp"
)

// The first pattern that matches wins: "Embedded Software Engineer" must become
// Embedded, so Software comes last.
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

	tooFar = regexp.MustCompile(`(?i)\b(staff|principal|lead|head|director|manager|vp|architect|intern|internship|stage|working student|recruiter|sales|account|cnc)\b`)

	technical = regexp.MustCompile(`(?i)technical (support|specialist|consultant)|(support|solutions|application|implementation) engineer|system administrator|\bit (engineer|specialist|support)`)
)

func TypeOf(title string) RoleType {
	for _, role := range roleTypes {
		if role.pattern.MatchString(title) {
			return role.kind
		}
	}
	return Other
}

func LevelFits(title string, kind RoleType) bool {
	switch kind {
	case FrontendDevOps:
		return !senior.MatchString(title) && !medior.MatchString(title)
	case Data, Embedded:
		return !senior.MatchString(title)
	}
	return true
}

func IsWanted(title string) bool {
	if tooFar.MatchString(title) {
		return false
	}
	return LooksTechnical(title)
}

func LooksTechnical(title string) bool {
	return TypeOf(title) != Other || technical.MatchString(title)
}
