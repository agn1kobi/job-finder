package applog

import (
	"regexp"
	"slices"
	"strings"

	"github.com/agn1kobi/job-finder/internal/mail"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

// find returns the application an update is about, or nil when it is a new
// one. It is unsure when the update may be about an application in the log but
// does not say which. A wrong row is worse than an email you check yourself.
func (log *Log) find(update mail.Update) (row *Application, unsure bool) {
	if update.Company == "" {
		return nil, true
	}
	company := vacancy.NameOf(update.Company)
	var atCompany, fits []*Application
	for _, row := range log.Applications {
		isRole := row.Role != "" && row.Role != "(company)" && row.Status != "skip"
		if !isRole {
			continue
		}
		sameTitle := update.Role != "" && containsTitle(row.Role, update.Role)
		if !log.nameOf(row).Same(company) {
			// Perhaps the email comes from a parent company or a recruiter.
			unsure = unsure || sameTitle
			continue
		}
		if update.Role != "" && vacancy.SameRole(row.Role, update.Role) {
			return row, false
		}
		atCompany = append(atCompany, row)
		if sameTitle && level(row.Role) == level(update.Role) {
			fits = append(fits, row)
		}
		unsure = unsure || resembles(row.Role, update.Role)
	}
	if update.Role == "" {
		fits = atCompany
		unsure = true
	}
	if len(fits) == 1 {
		return fits[0], false
	}
	return nil, unsure
}

// nameOf remembers the prepared names, because find looks at every application
// for every email.
func (log *Log) nameOf(row *Application) vacancy.CompanyName {
	name, known := log.names[row.Company]
	if !known {
		if log.names == nil {
			log.names = map[string]vacancy.CompanyName{}
		}
		name = vacancy.NameOf(row.Company)
		log.names[row.Company] = name
	}
	return name
}

// containsTitle is true when one title has all the words of the other. Emails
// put words around a title: "R123 Python Developer, received in good order".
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

// These words are in so many titles that sharing one means nothing.
var commonWord = regexp.MustCompile(`^(engineer|developer|software|senior|medior|junior|and|en|of|for|the|i+)$`)

// resembles is true when two titles share a word that says what the job is.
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
