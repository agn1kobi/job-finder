package company

import (
	"cmp"
	"regexp"
	"slices"
)

var techName = regexp.MustCompile(`(?i)tech|soft|data|digital|robot|system|cloud|cyber|automat|electron|\b(ai|it|ict|labs?)\b`)

// TechFirst puts the companies in front that most likely have a job for you.
func TechFirst(companies []Searched) {
	rank := func(c Searched) int {
		if techName.MatchString(c.Sponsor.Name) {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(companies, func(a, b Searched) int { return cmp.Compare(rank(a), rank(b)) })
}
