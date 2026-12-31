package applog

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/agn1kobi/job-finder/internal/mail"
)

// Apply writes the updates into the log, oldest first, so that the newest
// email decides. It returns a line for each change, and the updates that do
// not clearly belong to one application.
func (log *Log) Apply(updates []mail.Update) (changes []string, unclear []mail.Update) {
	updates = slices.Clone(updates)
	slices.SortStableFunc(updates, func(a, b mail.Update) int { return a.Email.Date.Compare(b.Email.Date) })

	for _, update := range updates {
		date := update.Email.Date.Format(time.DateOnly)
		row, unsure := log.find(update)
		if unsure {
			unclear = append(unclear, update)
			continue
		}
		if row == nil {
			row = &Application{Company: update.Company, Role: update.Role, Status: "applied", Note: "from Gmail"}
			if update.Result == mail.Waiting {
				row.DateApplied = date
			}
			log.Applications = append(log.Applications, row)
		} else {
			if update.Result == mail.Waiting && isFromLinkedIn(row) && date >= linkedInFirst && date < linkedInMarked {
				changes = append(changes, fmt.Sprintf("%s  %s: %s, date applied %s -> %s", date, row.Company, row.Role, row.DateApplied, date))
				row.DateApplied = date
			}
			if !isNews(row, update.Result, update.Email.Date) {
				continue
			}
		}
		before := row.Result
		row.setResult(update.Result, update.Email.Date)
		if row.Status == "to apply" {
			row.Status, row.DateApplied = "applied", date
		}
		changes = append(changes, fmt.Sprintf("%s  %s: %s, %s -> %s", date, row.Company, row.Role, orNew(before), update.Result))
	}
	return changes, unclear
}

// setResult changes the result, and remembers when we heard it.
func (row *Application) setResult(result mail.Result, heard time.Time) {
	row.Result, row.ResultDate, row.ResultAt = string(result), heard.Format(time.DateOnly), exactly(heard)
}

// exactly writes a time in UTC, so that < compares two of them correctly.
func exactly(moment time.Time) string {
	return moment.UTC().Format("2006-01-02T15:04:05Z")
}

func orNew(result string) string {
	if result == "" {
		return "new"
	}
	return result
}

// Applications made on LinkedIn from the middle of November were all marked as
// applied on one day in December. Their date_applied is the day of the click.
const (
	linkedInMarked = "2026-12-29"
	linkedInFirst  = "2026-11-15"
)

// isFromLinkedIn is false for a row that came from an email, because that has
// the real date.
func isFromLinkedIn(row *Application) bool {
	return row.DateApplied == linkedInMarked && !strings.HasPrefix(row.Note, "from Gmail")
}

// earliestApplied is the first day that you can have applied.
func earliestApplied(row *Application) string {
	if isFromLinkedIn(row) {
		return linkedInFirst
	}
	return row.DateApplied
}

// isNews is false for an email that must not change the row. Dates are text
// like 2026-12-30, so < compares them correctly.
func isNews(row *Application, result mail.Result, sent time.Time) bool {
	date := sent.Format(time.DateOnly)
	switch {
	case exactly(sent) < row.ResultAt:
		return false // the row already knows something newer from the same day
	case date < row.ResultDate:
		return false // the row already knows something newer
	case result != mail.Waiting && date < earliestApplied(row):
		return false // about an earlier application for the same role
	case strings.HasPrefix(row.Result, string(result)):
		return false // same result; also keeps "rejected after interview"
	case result == mail.Waiting:
		// A confirmation is only news for a new application, or when you
		// applied again after a rejection.
		return row.Result == "" || strings.HasPrefix(row.Result, string(mail.Rejected)) && date > row.ResultDate
	}
	return true
}
