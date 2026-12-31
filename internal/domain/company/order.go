package company

import (
	"cmp"
	"regexp"
	"slices"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

var techName = regexp.MustCompile(`(?i)tech|soft|data|digital|robot|system|cloud|cyber|automat|electron|\b(ai|it|ict|labs?)\b`)

// TechFirst puts the companies in front that most likely have a job for you.
func TechFirst(sponsors []vacancy.Sponsor) {
	rank := func(s vacancy.Sponsor) int {
		if techName.MatchString(s.Name) {
			return 0
		}
		return 1
	}
	slices.SortStableFunc(sponsors, func(a, b vacancy.Sponsor) int { return cmp.Compare(rank(a), rank(b)) })
}
