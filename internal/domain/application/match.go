package application

import (
	"regexp"
	"slices"
	"strings"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

func (log *Log) ApplicationOf(update mail.Update) (row *Application, unsure bool) {
	if row := log.chosen(update); row != nil {
		return row, false
	}
	return log.findFor(update)
}

func (log *Log) findFor(update mail.Update) (row *Application, unsure bool) {
	if update.Company == "" {
		return nil, true
	}
	atCompany, elsewhere := log.rolesAt(vacancy.NameOf(update.Company))
	if update.Role == "" {
		row := log.only(atCompany)
		return row, row == nil
	}
	sameRole := func(row *Application) bool { return vacancy.SameRole(row.Role, update.Role) }
	if i := slices.IndexFunc(atCompany, sameRole); i >= 0 {
		return log.originalOf(atCompany[i]), false
	}
	sameTitle := func(row *Application) bool { return containsTitle(row.Role, update.Role) }
	var fits []*Application
	for _, row := range atCompany {
		if sameTitle(row) && level(row.Role) == level(update.Role) {
			fits = append(fits, row)
		}
	}
	if row := log.only(fits); row != nil {
		return row, false
	}
	if !log.appliedAgain(atCompany, update) && couldBeAnother(atCompany, elsewhere, update) {
		return nil, true
	}
	return log.only(withoutRole(atCompany)), false
}

func couldBeAnother(atCompany, elsewhere []*Application, update mail.Update) bool {
	return slices.ContainsFunc(atCompany, func(row *Application) bool { return resembles(row.Role, update.Role) }) ||
		slices.ContainsFunc(elsewhere, func(row *Application) bool { return containsTitle(row.Role, update.Role) })
}

// A confirmation after a rejection is about another application, when all with such a title are over.
func (log *Log) appliedAgain(atCompany []*Application, update mail.Update) bool {
	found := false
	for _, row := range atCompany {
		if !resembles(row.Role, update.Role) {
			continue
		}
		if !log.originalOf(row).isOverBefore(update) {
			return false
		}
		found = true
	}
	return found
}

func (row *Application) isOverBefore(update mail.Update) bool {
	return update.Result == mail.Waiting && (row.Stage == Rejected || row.Stage == Closed) &&
		row.StageAt != "" && dayOf(exactly(update.Email.Date)) > dayOf(row.StageAt)
}

// You can apply somewhere without writing down the role. The email tells it later,
// also when you had given up on it without knowing any date.
func withoutRole(rows []*Application) (found []*Application) {
	for _, row := range rows {
		givenUp := row.Stage == Rejected && row.DateApplied == "" && row.StageAt == ""
		if !row.IsDuplicate() && row.Role == "" && (row.Stage == Applied || row.Stage == InProgress || givenUp) {
			found = append(found, row)
		}
	}
	return found
}

// only counts duplicates and their original as one.
func (log *Log) only(rows []*Application) (found *Application) {
	for _, row := range rows {
		original := log.originalOf(row)
		if found != nil && found != original {
			return nil
		}
		found = original
	}
	return found
}

func (log *Log) rolesAt(company vacancy.CompanyName) (atCompany, elsewhere []*Application) {
	for _, row := range log.Applications {
		if log.originalOf(row).Stage == Skipped {
			continue
		}
		if log.isAt(row, company) {
			atCompany = append(atCompany, row)
		} else {
			elsewhere = append(elsewhere, row)
		}
	}
	return atCompany, elsewhere
}

func (log *Log) isAt(row *Application, company vacancy.CompanyName) bool {
	return slices.ContainsFunc(log.companyNames(row), func(name string) bool { return log.nameOf(name).Same(company) })
}

func (log *Log) nameOf(text string) vacancy.CompanyName {
	name, known := log.names[text]
	if !known {
		if log.names == nil {
			log.names = map[string]vacancy.CompanyName{}
		}
		name = vacancy.NameOf(text)
		log.names[text] = name
	}
	return name
}

func containsTitle(a, b string) bool {
	short, long := strings.Fields(vacancy.Words(a)), strings.Fields(vacancy.Words(b))
	if len(short) > len(long) {
		short, long = long, short
	}
	for _, word := range short {
		if !slices.Contains(long, word) {
			return false
		}
	}
	return len(short) > 0
}

var commonWord = regexp.MustCompile(`^(engineer|developer|software|senior|medior|junior|and|en|of|for|the|i+)$`)

func resembles(a, b string) bool {
	inB := strings.Fields(vacancy.Words(b))
	return slices.ContainsFunc(strings.Fields(vacancy.Words(a)), func(word string) bool {
		return !commonWord.MatchString(word) && slices.Contains(inB, word)
	})
}

var levelWord = regexp.MustCompile(`(?i)\b(senior|medior|junior)\b`)

func level(title string) string {
	return strings.ToLower(strings.Join(levelWord.FindAllString(title, -1), " "))
}
