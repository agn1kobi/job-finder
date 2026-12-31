package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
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
	added, err := collector.Email(ctx)
	if err == nil {
		fmt.Printf("%s  %d new emails stored\n", time.Now().Format(time.DateTime), added)
	}
	return err
}

// The page cannot ask you to sign in to Gmail, so it uses the last time you did.
func savedGmail(ctx context.Context) (*http.Client, error) {
	credentials, err := setting("GMAIL_CREDENTIALS", credentialsPath)
	if err != nil {
		return nil, err
	}
	token, err := setting("GMAIL_TOKEN", tokenPath)
	if err != nil {
		return nil, err
	}
	return mail.NewClient(ctx, credentials, token)
}

func setting(name, path string) ([]byte, error) {
	if value := os.Getenv(name); value != "" {
		return []byte(value), nil
	}
	return os.ReadFile(path)
}
