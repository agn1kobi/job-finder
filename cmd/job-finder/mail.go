package main

import (
	"context"
	"fmt"
	"time"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/mail"
)

// Everything that could be about an application. ReadResult decides later.
const applicationSearch = `-in:sent -from:jobalerts-noreply@linkedin.com {application applying applied interview sollicitatie gesolliciteerd kandidaten}`

// trackMail is the mail command: read Gmail, work out what each email means,
// and show what would change in the log. Only save writes it.
func trackMail(since time.Time, save bool) error {
	client, err := mail.SignIn(context.Background(), credentialsPath, tokenPath)
	if err != nil {
		return err
	}
	emails, err := mail.FetchEmails(client, mail.GmailURL, "after:"+since.Format("2006/01/02")+" "+applicationSearch)
	if err != nil {
		return err
	}
	// Open the log only now: signing in and reading email is slow, and saving
	// an older copy would undo what you clicked on the page in the meantime.
	log, err := applog.Open(logPath)
	if err != nil {
		return err
	}

	changes, unclear := log.Apply(mail.ReadUpdates(emails))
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
