package applog

import (
	"slices"
	"strings"
	"time"

	"github.com/agn1kobi/job-finder/internal/mail"
)

type Change struct {
	Before  Application
	After   *Application
	Updates []mail.Update
}

func (c *Change) IsNew() bool { return c.Before == Application{} }

func (log *Log) Apply(updates []mail.Update) (changes []*Change, unclear []mail.Update) {
	updates = slices.Clone(updates)
	slices.SortStableFunc(updates, func(a, b mail.Update) int { return a.Email.Date.Compare(b.Email.Date) })

	changeOf := map[*Application]*Change{}
	for _, update := range updates {
		row, unsure := log.find(update)
		if unsure {
			unclear = append(unclear, update)
			continue
		}
		var before Application
		if row == nil {
			row = log.add(update)
		} else {
			before = *row
		}
		row.apply(update)
		if *row == before {
			continue
		}
		change := changeOf[row]
		if change == nil {
			change = &Change{Before: before, After: row}
			changeOf[row] = change
			changes = append(changes, change)
		}
		change.Updates = append(change.Updates, update)
	}
	return changes, unclear
}

func (log *Log) add(update mail.Update) *Application {
	row := &Application{Company: update.Company, Role: update.Role, Status: "applied", Note: "from Gmail"}
	if update.Result == mail.Waiting {
		row.DateApplied = update.Email.Date.Format(time.DateOnly)
	}
	log.Applications = append(log.Applications, row)
	return row
}

func (row *Application) apply(update mail.Update) {
	date := update.Email.Date.Format(time.DateOnly)
	if update.Result == mail.Waiting && isFromLinkedIn(row) && date >= linkedInFirst && date < linkedInMarked {
		row.DateApplied = date
	}
	if !isNews(row, update.Result, update.Email.Date) {
		return
	}
	row.setResult(update.Result, update.Email.Date)
	if row.Status == "to apply" {
		row.Status, row.DateApplied = "applied", date
	}
}

func (row *Application) setResult(result mail.Result, heard time.Time) {
	row.Result, row.ResultDate, row.ResultAt = string(result), heard.Format(time.DateOnly), exactly(heard)
}

func exactly(moment time.Time) string {
	return moment.UTC().Format("2006-01-02T15:04:05Z")
}

// Applications made on LinkedIn from the middle of November were all marked as
// applied on one day in December, so their date_applied is the day of the click.
const (
	linkedInMarked = "2026-12-29"
	linkedInFirst  = "2026-11-15"
)

func isFromLinkedIn(row *Application) bool {
	return row.DateApplied == linkedInMarked && !strings.HasPrefix(row.Note, "from Gmail")
}

func earliestApplied(row *Application) string {
	if isFromLinkedIn(row) {
		return linkedInFirst
	}
	return row.DateApplied
}

func isNews(row *Application, result mail.Result, sent time.Time) bool {
	date := sent.Format(time.DateOnly)
	switch {
	case exactly(sent) < row.ResultAt:
		return false
	case date < row.ResultDate:
		return false
	case result != mail.Waiting && date < earliestApplied(row):
		return false
	case strings.HasPrefix(row.Result, string(result)):
		return false
	case result == mail.Waiting:
		return row.Result == "" || strings.HasPrefix(row.Result, string(mail.Rejected)) && date > row.ResultDate
	}
	return true
}
