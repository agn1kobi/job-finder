package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/database"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/mail"
)

// syncMail is the sync command: store the emails that we do not have yet. With
// every it keeps running and looks again after that time.
func syncMail(ctx context.Context, since time.Time, every time.Duration) error {
	for {
		err := syncOnce(ctx, since)
		if every == 0 {
			return err
		}
		if err != nil {
			fmt.Fprintln(os.Stderr, "sync:", err) // the next round may work again
		}
		time.Sleep(every)
	}
}

func syncOnce(ctx context.Context, since time.Time) error {
	pool, err := database.Open(ctx, database.URL())
	if err != nil {
		return err
	}
	defer pool.Close()
	return download(ctx, inbox.NewStore(pool), since)
}

func download(ctx context.Context, store *inbox.Store, since time.Time) error {
	client, err := mail.SignIn(ctx, credentialsPath, tokenPath)
	if err != nil {
		return err
	}
	added, err := inbox.Sync(ctx, client, mail.GmailURL, store, since)
	fmt.Printf("%s  %d new emails stored\n", time.Now().Format(time.DateTime), added)
	return err
}

// trackMail is the mail command: get the new emails, work out what each one
// means, and show what would change in the log. Only save writes it.
func trackMail(ctx context.Context, since time.Time, save bool) error {
	pool, err := database.Open(ctx, database.URL())
	if err != nil {
		return err
	}
	defer pool.Close()
	store := inbox.NewStore(pool)
	if err := download(ctx, store, since); err != nil {
		return err
	}
	emails, err := store.AboutApplications(ctx, since)
	if err != nil {
		return err
	}
	// Open the log only now: downloading email is slow, and saving
	// an older copy would undo what you clicked on the page in the meantime.
	log, err := applog.Open(logPath)
	if err != nil {
		return err
	}

	changes, unclear := log.Apply(mail.ReadUpdates(emails))
	fmt.Printf("%d emails about applications\n\n%d changes\n", len(emails), len(changes))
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
