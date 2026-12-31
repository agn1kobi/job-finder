package vacancy

import (
	"regexp"
)

// The first pattern that matches wins: "Embedded Software Engineer" must become
// Embedded, so Software comes after it.
var roleTypes = []struct {
	kind    RoleType
	pattern *regexp.Regexp
}{
	{PLCScada, regexp.MustCompile(`(?i)\bplc\b|scada|controls? engineer|mechatronic|robotics`)},
	{Embedded, regexp.MustCompile(`(?i)embedded|firmware|\blinux\b|\bfpga\b`)},
	{Data, regexp.MustCompile(`(?i)data (platform )?engineer|analytics engineer|\betl\b`)},
	{FrontendDevOps, regexp.MustCompile(`(?i)front.?end|devops|\bsre\b|site reliability|(platform|cloud|infrastructure) engineer`)},
	{Software, regexp.MustCompile(`(?i)software.*(engineer|develop|ontwikkel|programm)|developer|\b(web|app|applicatie|back.?end)?-?ontwikkelaar|programm(er|eur)|full.?stack|back.?end`)},
	{Software, regexp.MustCompile(`(?i)(\b(java|kotlin|python|php|golang|typescript|node|ruby|rust|scala)\b|\.net\b|c#|c\+\+).*engineer`)},
	{NearSoftware, regexp.MustCompile(`(?i)software|(product|ai|machine learning|ml|forward deployed|integration|qa|test) engineer`)},
	{PLCScada, regexp.MustCompile(`(?i)automation engineer`)},
}

var isSoftware = regexp.MustCompile(`(?i)^software`)

// These develop or program something else than software.
var otherWork = regexp.MustCompile(`(?i)\b(business|product|sales|market|land|property|project|process|content|concept|learning|training|talent|curriculum|food|recipe|formulation|gebieds|vastgoed)[ -]?(developer|ontwikkelaar)|(\bcam|\bcnc|las(robot)?|robot)[ -]?programm|robot operator|operator.*robot|^(hire a|cv-voorbeeld)\b|developer (center|advocate)`)

var (
	senior = regexp.MustCompile(`(?i)\b(senior|sr)\b`)
	medior = regexp.MustCompile(`(?i)\b(medior|mid|mid.?level)\b`)

	tooFar = regexp.MustCompile(`(?i)\b(staff|principal|lead|head|director|manager|vp|architect|intern|internship|stage|working student|recruiter|sales|account|accountmanager|cnc|monteur|technician|stagiaire?|afstudeer\w*)\b|stagiair\(e\)`)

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
	if tooFar.MatchString(title) || otherWork.MatchString(title) && !isSoftware.MatchString(title) {
		return false
	}
	return LooksTechnical(title)
}

func LooksTechnical(title string) bool {
	return TypeOf(title) != Other || technical.MatchString(title)
}
