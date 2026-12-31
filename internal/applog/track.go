package applog

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/agn1kobi/job-finder/internal/mail"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

// Apply writes the updates into the log, oldest first, so that the newest
// email decides. It returns a line for each change, and the updates that do
// not clearly belong to one application.
func (log *Log) Apply(updates []mail.Update) (changes []string, unclear []mail.Update) {
	updates = slices.Clone(updates)
	slices.SortStableFunc(updates, func(a, b mail.Update) int { return a.Email.Date.Compare(b.Email.Date) })

	for _, update := range updates {
		date := update.Email.Date.Format(time.DateOnly)
		row := log.find(update)
		if row == nil {
			if update.Company == "" || update.Role == "" {
				unclear = append(unclear, update)
				continue
			}
			row = Row{"company": update.Company, "role": update.Role, "status": "applied", "note": "from Gmail"}
			if update.Result == mail.Waiting {
				row["date_applied"] = date
			}
			log.Rows = append(log.Rows, row)
		} else {
			if update.Result == mail.Waiting && isFromLinkedIn(row) && date >= linkedInFirst && date < linkedInMarked {
				changes = append(changes, fmt.Sprintf("%s  %s: %s, date applied %s -> %s", date, row["company"], row["role"], row["date_applied"], date))
				row["date_applied"] = date
			}
			if !isNews(row, update.Result, date) {
				continue
			}
		}
		before := row["result"]
		row["result"], row["result_date"] = string(update.Result), date
		if row["status"] == "to apply" {
			row["status"], row["date_applied"] = "applied", date
		}
		changes = append(changes, fmt.Sprintf("%s  %s: %s, %s -> %s", date, row["company"], row["role"], orNew(before), update.Result))
	}
	return changes, unclear
}

func orNew(result string) string {
	if result == "" {
		return "new"
	}
	return result
}

// find returns the application an update is about, or nil. Without a role in
// the email, it must be the only application at that company.
func (log *Log) find(update mail.Update) Row {
	var atCompany []Row
	for _, row := range log.Rows {
		isRole := row["role"] != "" && row["role"] != "(company)" && row["status"] != "skip"
		if !isRole || !vacancy.SameCompany(row["company"], update.Company) {
			continue
		}
		if update.Role != "" && vacancy.SameRole(row["role"], update.Role) {
			return row
		}
		atCompany = append(atCompany, row)
	}
	if update.Role == "" && len(atCompany) == 1 {
		return atCompany[0]
	}
	return nil
}

// Applications made on LinkedIn from the middle of November were all marked as
// applied on one day in December. Their date_applied is the day of the click.
const (
	linkedInMarked = "2026-12-29"
	linkedInFirst  = "2026-11-15"
)

// isFromLinkedIn is false for a row that came from an email, because that has
// the real date.
func isFromLinkedIn(row Row) bool {
	return row["date_applied"] == linkedInMarked && !strings.HasPrefix(row["note"], "from Gmail")
}

// earliestApplied is the first day that you can have applied.
func earliestApplied(row Row) string {
	if isFromLinkedIn(row) {
		return linkedInFirst
	}
	return row["date_applied"]
}

// isNews is false for an email that must not change the row. Dates are text
// like 2026-12-30, so < compares them correctly.
func isNews(row Row, result mail.Result, date string) bool {
	switch {
	case date < row["result_date"]:
		return false // the row already knows something newer
	case result != mail.Waiting && date < earliestApplied(row):
		return false // about an earlier application for the same role
	case strings.HasPrefix(row["result"], string(result)):
		return false // same result; also keeps "rejected after interview"
	case result == mail.Waiting:
		// A confirmation is only news for a new application, or when you
		// applied again after a rejection.
		return row["result"] == "" || strings.HasPrefix(row["result"], string(mail.Rejected)) && date > row["result_date"]
	}
	return true
}
