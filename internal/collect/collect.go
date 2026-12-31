// Package collect does the work behind the buttons: checking email, downloading
// jobs and making a backup.
package collect

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/infrastructure/backup"
	"github.com/agn1kobi/job-finder/internal/infrastructure/jobsite"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
)

type Collector struct {
	Pool     *pgxpool.Pool
	Internet *http.Client
	Gmail    func(context.Context) (*http.Client, error)
	GmailURL string
	Since    time.Time
}

func (c *Collector) Email(ctx context.Context, progress inbox.Progress) (added int, err error) {
	err = repository.NewRuns(c.Pool).Record(ctx, health.Sync, func() (health.Result, error) {
		if added, err = c.newEmails(ctx, progress); err != nil {
			return health.Result{Found: added}, err
		}
		return health.Result{Found: added}, c.linkEmails(ctx)
	})
	return added, err
}

func (c *Collector) newEmails(ctx context.Context, progress inbox.Progress) (int, error) {
	client, err := c.Gmail(ctx)
	if err != nil {
		return 0, err
	}
	return inbox.Sync(ctx, client, c.GmailURL, repository.NewEmails(c.Pool), c.Since, progress)
}

func (c *Collector) linkEmails(ctx context.Context) error {
	emails, err := repository.NewEmails(c.Pool).AboutApplications(ctx)
	if err != nil {
		return err
	}
	return repository.NewApplications(c.Pool).LinkEmails(ctx, mail.ReadUpdates(emails))
}

func (c *Collector) Jobs(ctx context.Context) (counts health.Result, err error) {
	boards, err := repository.NewCompanies(c.Pool).Boards(ctx)
	if err != nil {
		return counts, err
	}
	err = repository.NewRuns(c.Pool).Record(ctx, health.Fetch, func() (health.Result, error) {
		results := jobsite.FetchAll(c.Internet, boards)
		counts = countJobs(results)
		if counts.Failed == len(boards) {
			return counts, errors.New("no board could be read: does the internet work?")
		}
		return counts, repository.NewJobs(c.Pool).Save(ctx, results)
	})
	return counts, err
}

func countJobs(results []company.Fetched) (counts health.Result) {
	for _, result := range results {
		counts.Found += len(result.Jobs)
		if result.Err != nil {
			counts.Failed++
			fmt.Fprintf(os.Stderr, "skipped %s: %v\n", result.Board.Sponsor.Name, result.Err)
		}
	}
	return counts
}

func (c *Collector) Backup(ctx context.Context, w io.Writer) error {
	var file *os.File
	err := repository.NewRuns(c.Pool).Record(ctx, health.Backup, func() (result health.Result, err error) {
		file, result.Found, err = backup.Temporary(ctx, c.Pool)
		return result, err
	})
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = io.Copy(w, file)
	return err
}
