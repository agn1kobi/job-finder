package main

import (
	"context"
	"fmt"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/health"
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
	return withDatabase(ctx, func(pool *pgxpool.Pool) error { return download(ctx, pool, since) })
}

// download gets the new emails, and remembers how that went.
func download(ctx context.Context, pool *pgxpool.Pool, since time.Time) error {
	return health.NewStore(pool).Record(ctx, health.Sync, func() (health.Result, error) {
		added, err := newEmails(ctx, inbox.NewStore(pool), since)
		return health.Result{Found: added}, err
	})
}

func newEmails(ctx context.Context, store *inbox.Store, since time.Time) (int, error) {
	client, err := mail.SignIn(ctx, credentialsPath, tokenPath)
	if err != nil {
		return 0, err
	}
	added, err := inbox.Sync(ctx, client, mail.GmailURL, store, since)
	fmt.Printf("%s  %d new emails stored\n", time.Now().Format(time.DateTime), added)
	return added, err
}

// trackMail is the mail command: get the new emails, work out what each one
// means, and show what would change in the log. Only save writes it.
func trackMail(ctx context.Context, pool *pgxpool.Pool, since time.Time, save bool) error {
	if err := download(ctx, pool, since); err != nil {
		return err
	}
	emails, err := inbox.NewStore(pool).AboutApplications(ctx, since)
	if err != nil {
		return err
	}
	log, err := applog.NewStore(pool).Load(ctx)
	if err != nil {
		return err
	}
	updates := mail.ReadUpdates(emails)
	changes, unclear := log.Apply(updates)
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
	// Apply them again inside Update, in case something changed in between.
	return applog.NewStore(pool).Update(ctx, func(log *applog.Log) error {
		log.Apply(updates)
		return nil
	})
}
