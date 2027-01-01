package application

import (
	"slices"
	"strings"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

// OthersAt are your other applications at the same company.
func (log *Log) OthersAt(row *Application) (others []*Application) {
	for _, other := range log.Applications {
		if other.ID != row.ID && other.CompanyID == row.CompanyID && !other.IsDuplicate() {
			others = append(others, other)
		}
	}
	return others
}

// LooksLike gives an application at the same company that could be for the same job. It is only a
// hint, because a company can have two jobs with almost the same title.
func (log *Log) LooksLike(row *Application) *Application {
	var found *Application
	for _, other := range log.OthersAt(row) {
		if !almostSameTitle(row.Role, other.Role) {
			continue
		}
		if other.Stage != ToApply {
			return other
		}
		found = other
	}
	return found
}

// almostSameTitle ignores words that say little, so "Senior Backend Developer" is almost "Backend Engineer".
func almostSameTitle(a, b string) bool {
	short, long := tellingWords(a), tellingWords(b)
	if len(short) > len(long) {
		short, long = long, short
	}
	if len(short) == 0 {
		return len(long) == 0 && a != "" && b != ""
	}
	return !slices.ContainsFunc(short, func(word string) bool { return !slices.Contains(long, word) })
}

func tellingWords(title string) []string {
	return slices.DeleteFunc(strings.Fields(vacancy.Words(title)), commonWord.MatchString)
}
