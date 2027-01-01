package application

import (
	"cmp"
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

type Link struct {
	Update      mail.Update  // has only the id of the email when it says nothing new
	Application *Application // nil when you have to say which one it is
}

// Apply changes the applications to what the emails say, the oldest email first. An email that it
// cannot be sure about changes nothing, and gets no application.
func (log *Log) Apply(updates []mail.Update) (links []Link) {
	updates = slices.Clone(updates)
	slices.SortStableFunc(updates, func(a, b mail.Update) int {
		return cmp.Or(a.Email.Date.Compare(b.Email.Date), confirmationFirst(a, b))
	})
	for _, update := range updates {
		row, unsure := log.ApplicationOf(update)
		if row == nil && (update.Ignored || unsure && log.isSettled(update)) {
			continue
		}
		if row == nil && !unsure {
			row = log.add(update)
		}
		links = append(links, log.link(update, row))
	}
	return links
}

func confirmationFirst(a, b mail.Update) int {
	switch {
	case a.Result == b.Result:
		return 0
	case a.Result == mail.Waiting:
		return -1
	case b.Result == mail.Waiting:
		return 1
	}
	return 0
}

func (log *Log) link(update mail.Update, row *Application) Link {
	if row != nil && !update.Ignored {
		row.apply(update)
	}
	return Link{update, row}
}

// Read is Apply for emails in conversations. What we cannot tell from an email itself, we can from its
// conversation, when the others in it are all about one application.
func (log *Log) Read(updates []mail.Update, conversations map[string]string) []Link {
	links := log.Apply(updates)
	about := aboutOne(links, conversations)
	linked := map[string]bool{}
	for i, link := range links {
		linked[link.Update.Email.ID] = true
		if row := about[conversations[link.Update.Email.ID]]; link.Application == nil && row != nil {
			links[i] = log.link(link.Update, row)
		}
	}
	for email, conversation := range conversations {
		if row := about[conversation]; row != nil && !linked[email] {
			links = append(links, Link{mail.Update{Email: mail.Email{ID: email}}, row})
		}
	}
	return links
}

// aboutOne has the application of each conversation, nil when it is about more than one.
func aboutOne(links []Link, conversations map[string]string) map[string]*Application {
	about := map[string]*Application{}
	for _, link := range links {
		conversation := conversations[link.Update.Email.ID]
		if conversation == "" || link.Application == nil {
			continue
		}
		if known, found := about[conversation]; found && known != link.Application {
			about[conversation] = nil
		} else {
			about[conversation] = link.Application
		}
	}
	return about
}

// isSettled is for an email that changes nothing, whichever application it is about: a confirmation from
// when you applied there, or a rejection when all applications there are already over.
func (log *Log) isSettled(update mail.Update) bool {
	rows, _ := log.rolesAt(vacancy.NameOf(update.Company))
	switch update.Result {
	case mail.Waiting:
		return slices.ContainsFunc(rows, func(row *Application) bool {
			return row.Stage != ToApply && row.appliedAround(update.Email.Date) && !areDifferent(row.Role, update.Role)
		})
	case mail.Rejected:
		return len(rows) > 0 && !slices.ContainsFunc(rows, func(row *Application) bool { return !row.isOver() })
	}
	return false
}

func (row *Application) isOver() bool { return row.Stage == Rejected || row.Stage == Closed }

func (row *Application) appliedAround(moment time.Time) bool {
	const day = 24 * time.Hour
	return row.DateApplied != "" &&
		row.DateApplied >= moment.Add(-day).Format(time.DateOnly) && row.DateApplied <= moment.Add(day).Format(time.DateOnly)
}

func (log *Log) chosen(update mail.Update) *Application {
	id := cmp.Or(update.ChosenID, update.EarlierID)
	if id == "" {
		return nil
	}
	row, err := log.Find(id)
	if err != nil {
		return nil
	}
	return log.originalOf(row)
}

func (log *Log) AtCompany(name string) []*Application {
	rows, _ := log.rolesAt(vacancy.NameOf(name))
	return slices.DeleteFunc(rows, func(row *Application) bool { return row.ID == "" || row.IsDuplicate() })
}
