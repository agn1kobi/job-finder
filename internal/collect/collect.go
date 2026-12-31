// Package collect does the work behind the buttons and the commands: checking
// email, downloading jobs and making a backup.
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

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/backup"
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/mail"
	"github.com/agn1kobi/job-finder/internal/search"
)

type Collector struct {
	Pool     *pgxpool.Pool
	Internet *http.Client
	Gmail    func(context.Context) (*http.Client, error)
	GmailURL string
	Boards   string
	Since    time.Time
}

func (c *Collector) Email(ctx context.Context, progress inbox.Progress) (added int, err error) {
	err = health.NewStore(c.Pool).Record(ctx, health.Sync, func() (health.Result, error) {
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
	return inbox.Sync(ctx, client, c.GmailURL, inbox.NewStore(c.Pool), c.Since, progress)
}

func (c *Collector) linkEmails(ctx context.Context) error {
	emails, err := inbox.NewStore(c.Pool).AboutApplications(ctx)
	if err != nil {
		return err
	}
	return applog.NewStore(c.Pool).LinkEmails(ctx, mail.ReadUpdates(emails))
}

func (c *Collector) Jobs(ctx context.Context) (counts health.Result, err error) {
	boards, err := board.ReadList(c.Boards)
	if err != nil {
		return counts, err
	}
	found, err := search.NewStore(c.Pool).Boards(ctx)
	if err != nil {
		return counts, err
	}
	boards = append(boards, found...)
	err = health.NewStore(c.Pool).Record(ctx, health.Fetch, func() (health.Result, error) {
		results := board.FetchAll(c.Internet, boards)
		counts = countJobs(results)
		if counts.Failed == len(boards) {
			return counts, errors.New("no board could be read: does the internet work?")
		}
		return counts, joblist.NewStore(c.Pool).Save(ctx, results)
	})
	return counts, err
}

func countJobs(results []board.Result) (counts health.Result) {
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
	err := health.NewStore(c.Pool).Record(ctx, health.Backup, func() (result health.Result, err error) {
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
