package company

import (
	"slices"
	"strings"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

type Named struct {
	ID         string
	Name       string
	OtherNames []string // how you or an email called it before
	Applied    bool
}

// Called finds the company that an application with this name is at. It only picks one when
// exactly one fits, because a guess could be wrong.
func Called(name string, companies []Named) (id string, found bool) {
	if id, found = onlyOne(companies, func(c Named) bool { return c.wasCalled(name) }); found {
		return id, true
	}
	wanted := vacancy.NameOf(name)
	return onlyOne(companies, func(c Named) bool { return vacancy.NameOf(c.Name).Equal(wanted) })
}

func (c Named) wasCalled(name string) bool {
	return c.Applied && strings.EqualFold(c.Name, name) ||
		slices.ContainsFunc(c.OtherNames, func(other string) bool { return strings.EqualFold(other, name) })
}

func onlyOne(companies []Named, fits func(Named) bool) (id string, found bool) {
	for _, c := range companies {
		if !fits(c) {
			continue
		}
		if found {
			return "", false
		}
		id, found = c.ID, true
	}
	return id, found
}
