package main

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/collect"
	"github.com/agn1kobi/job-finder/internal/mail"
)

func newCollector(pool *pgxpool.Pool, client *http.Client) *collect.Collector {
	return &collect.Collector{
		Pool: pool, Internet: client, Gmail: savedGmail, GmailURL: mail.GmailURL, Boards: boardsPath, Since: firstEmail,
	}
}

func syncEmail(ctx context.Context, collector *collect.Collector) error {
	collector.Gmail = func(ctx context.Context) (*http.Client, error) { return mail.SignIn(ctx, credentialsPath, tokenPath) }
	added, err := collector.Email(ctx, func(done, total int) {
		fmt.Printf("%d of %d new emails stored. Google allows about 100 a minute.\n", done, total)
	})
	if err == nil {
		fmt.Printf("%s  %d new emails stored\n", time.Now().Format(time.DateTime), added)
	}
	return err
}

// The page cannot ask you to sign in to Gmail, so it uses the last time you did.
func savedGmail(ctx context.Context) (*http.Client, error) {
	return mail.SavedClient(ctx, credentialsPath, tokenPath)
}
