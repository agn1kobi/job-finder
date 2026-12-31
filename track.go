package main

import (
	"context"
	"fmt"
	"slices"
	"strings"
	"time"
)

// Everything that could be about an application. ReadResult decides later.
const applicationSearch = `-in:sent -from:jobalerts-noreply@linkedin.com {application applying applied interview sollicitatie gesolliciteerd kandidaten}`

// trackMail is the mail command: read Gmail, work out what each email means,
// and show what would change in the log. Only save writes it.
func trackMail(since time.Time, save bool) error {
	client, err := SignIn(context.Background())
	if err != nil {
		return err
	}
	emails, err := FetchEmails(client, gmailURL, "after:"+since.Format("2006/01/02")+" "+applicationSearch)
	if err != nil {
		return err
	}
	// Open the log only now: signing in and reading email is slow, and saving
	// an older copy would undo what you clicked on the page in the meantime.
	log, err := OpenLog(logPath)
	if err != nil {
		return err
	}

	changes, unclear := log.Apply(ReadUpdates(emails))
	fmt.Printf("%d emails read\n\n%d changes\n", len(emails), len(changes))
	for _, change := range changes {
		fmt.Println(" ", change)
	}
	fmt.Printf("\n%d emails to look at yourself\n", len(unclear))
	for _, update := range unclear {
		fmt.Printf("  %s  %s: %s (%s)\n", update.Email.Date.Format("2 Jan"), update.Company, update.Email.Subject, update.Result)
	}
	if !save {
		fmt.Println("\nNothing saved. Add -save to write the changes to the log.")
		return nil
	}
	if err := log.Save(logPath); err != nil {
		return err
	}
	fmt.Printf("\nSaved to %s\n", logPath)
	return nil
}

// Apply writes the updates into the log, oldest first, so that the newest
// email decides. It returns a line for each change, and the updates that do
// not clearly belong to one application.
func (log *LogFile) Apply(updates []Update) (changes []string, unclear []Update) {
	updates = slices.Clone(updates)
	slices.SortStableFunc(updates, func(a, b Update) int { return a.Email.Date.Compare(b.Email.Date) })

	for _, update := range updates {
		date := update.Email.Date.Format(time.DateOnly)
		row := log.find(update)
		if row == nil {
			if update.Company == "" || update.Role == "" {
				unclear = append(unclear, update)
				continue
			}
			row = Row{"company": update.Company, "role": update.Role, "status": "applied", "note": "from Gmail"}
			if update.Result == Waiting {
				row["date_applied"] = date
			}
			log.Rows = append(log.Rows, row)
		} else if !isNews(row, update.Result, date) {
			continue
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
func (log *LogFile) find(update Update) Row {
	var atCompany []Row
	for _, row := range log.Rows {
		isRole := row["role"] != "" && row["role"] != "(company)" && row["status"] != "skip"
		if !isRole || !sameCompany(row["company"], update.Company) {
			continue
		}
		if update.Role != "" && sameRole(row["role"], update.Role) {
			return row
		}
		atCompany = append(atCompany, row)
	}
	if update.Role == "" && len(atCompany) == 1 {
		return atCompany[0]
	}
	return nil
}

// isNews is false for an email that must not change the row. Dates are text
// like 2026-12-30, so < compares them correctly.
func isNews(row Row, result Result, date string) bool {
	switch {
	case date < row["result_date"]:
		return false // the row already knows something newer
	case result != Waiting && date < row["date_applied"]:
		return false // about an earlier application for the same role
	case strings.HasPrefix(row["result"], string(result)):
		return false // same result; also keeps "rejected after interview"
	case result == Waiting:
		// A confirmation is only news for a new application, or when you
		// applied again after a rejection.
		return row["result"] == "" || strings.HasPrefix(row["result"], string(Rejected)) && date > row["result_date"]
	}
	return true
}
