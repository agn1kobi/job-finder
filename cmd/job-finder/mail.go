package main

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/mail"
)

// download is the sync command: store the emails that we do not have yet, and
// remember how that went.
func download(ctx context.Context, pool *pgxpool.Pool, since time.Time) error {
	return health.NewStore(pool).Record(ctx, health.Sync, func() (health.Result, error) {
		added, err := newEmails(ctx, inbox.NewStore(pool), since)
		if err == nil {
			err = linkEmails(ctx, pool)
		}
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

// linkEmails works out again which application each stored email is about.
func linkEmails(ctx context.Context, pool *pgxpool.Pool) error {
	emails, err := inbox.NewStore(pool).AboutApplications(ctx)
	if err != nil {
		return err
	}
	return applog.NewStore(pool).LinkEmails(ctx, mail.ReadUpdates(emails))
}
