package application

import (
	"regexp"
	"slices"
	"strings"
	"time"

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
	if len(atCompany) == 0 {
		return log.findElsewhere(elsewhere, update)
	}
	if update.Role == "" {
		row := log.findWithoutRole(atCompany, update)
		return row, row == nil
	}
	if row := log.withRole(atCompany, update.Role); row != nil {
		return row, false
	}
	if log.appliedAgain(atCompany, update) || isForAnother(atCompany, elsewhere, update) {
		return log.only(withoutRole(atCompany)), false
	}
	if couldBeAnother(atCompany, elsewhere, update) {
		row := log.only(mentioned(atCompany, update.Email))
		return row, row == nil
	}
	return log.only(withoutRole(atCompany)), false
}

func (log *Log) withRole(rows []*Application, role string) *Application {
	if i := slices.IndexFunc(rows, func(row *Application) bool { return vacancy.SameRole(row.Role, role) }); i >= 0 {
		return log.originalOf(rows[i])
	}
	var fits []*Application
	for _, row := range rows {
		if containsTitle(row.Role, role) && level(row.Role) == level(role) {
			fits = append(fits, row)
		}
	}
	return log.only(fits)
}

func (log *Log) findWithoutRole(atCompany []*Application, update mail.Update) *Application {
	if row := log.only(atCompany); row != nil {
		return row
	}
	if row := log.only(mentioned(atCompany, update.Email)); row != nil {
		return row
	}
	if update.Result == mail.Waiting {
		return nil
	}
	return log.only(log.madeBefore(atCompany, update))
}

// An email cannot be about an application that you made later. One that already has a rejection still
// counts, because a company can send another email about it.
func (log *Log) madeBefore(rows []*Application, update mail.Update) (found []*Application) {
	sent := update.Email.Date.Format(time.DateOnly)
	for _, row := range rows {
		if original := log.originalOf(row); original.Stage != ToApply && original.DateApplied <= sent {
			found = append(found, original)
		}
	}
	return found
}

// findElsewhere is for an email from a company that is not in the list under this name.
func (log *Log) findElsewhere(rows []*Application, update mail.Update) (row *Application, unsure bool) {
	var named []*Application
	text := wordsOf(update.Email)
	for _, row := range rows {
		if len(row.Company) >= shortestName && strings.Contains(text, " "+vacancy.Words(vacancy.WithoutLegalForm(row.Company))+" ") {
			named = append(named, row)
		}
	}
	if update.Role != "" {
		row = log.withRole(named, update.Role)
	} else {
		row = log.only(mentioned(named, update.Email))
	}
	if row != nil {
		return row, false
	}
	if update.Result == mail.Waiting {
		return nil, update.IsCompanyGuessed || slices.ContainsFunc(rows, func(row *Application) bool { return isSameClick(row, update) })
	}
	return nil, update.Role == "" || couldBeAnother(nil, rows, update)
}

// A confirmation is about a new application when no title there can be the same job.
func isForAnother(atCompany, elsewhere []*Application, update mail.Update) bool {
	return update.Result == mail.Waiting &&
		!slices.ContainsFunc(atCompany, func(row *Application) bool { return !areDifferent(row.Role, update.Role) }) &&
		!slices.ContainsFunc(elsewhere, func(row *Application) bool { return isSameClick(row, update) })
}

// areDifferent is when both titles have a word that the other one misses: "Backend Engineer Payments"
// and "Backend Engineer Search".
func areDifferent(a, b string) bool {
	return hasOwnWord(a, b) && hasOwnWord(b, a)
}

func hasOwnWord(title, other string) bool {
	others := strings.Fields(vacancy.Words(other))
	return slices.ContainsFunc(strings.Fields(vacancy.Words(title)), func(word string) bool {
		return !commonWord.MatchString(word) && !slices.ContainsFunc(others, func(other string) bool { return startAlike(word, other) })
	})
}

// A typing mistake or another ending does not make it another job.
func startAlike(a, b string) bool {
	const enough = 5
	return a == b || len(a) >= enough && len(b) >= enough && a[:enough] == b[:enough]
}

// Shorter names are also in emails by chance.
const shortestName = 4

// You can apply through a recruiter, who sends the confirmation under another name.
func isSameClick(row *Application, update mail.Update) bool {
	return update.Role != "" && vacancy.SameRole(row.Role, update.Role) && (row.Stage == ToApply || row.appliedAround(update.Email.Date))
}

func wordsOf(email mail.Email) string {
	return " " + vacancy.Words(email.FromName+" "+email.Subject+" "+email.Body) + " "
}

// mentioned leaves out a title that is only there as a part of a longer one.
func mentioned(rows []*Application, email mail.Email) (found []*Application) {
	text := wordsOf(email)
	slices.SortStableFunc(rows, func(a, b *Application) int { return len(b.Role) - len(a.Role) })
	for _, row := range rows {
		title := " " + vacancy.Words(row.Role) + " "
		if title != "  " && strings.Contains(text, title) {
			found = append(found, row)
			text = strings.ReplaceAll(text, title, " | ")
		}
	}
	return found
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
	return update.Result == mail.Waiting && row.isOver() &&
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
