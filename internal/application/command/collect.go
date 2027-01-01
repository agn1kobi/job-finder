package command

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

// Progress hears how much is done and saved.
type Progress func(done, total int) error

func (c *Commands) downloadEmails(ctx context.Context, progress Progress) (added int, err error) {
	err = c.Runs.Record(ctx, health.Sync, func() (health.Result, error) {
		if err := c.Inbox.Download(ctx, c.Emails.Missing, func(part []mail.Message, total int) error {
			if err := c.Emails.Save(ctx, part); err != nil {
				return err
			}
			added += len(part)
			return progress(added, total)
		}); err != nil {
			return health.Result{Found: added}, err
		}
		return health.Result{Found: added}, c.linkEmails(ctx)
	})
	return added, err
}

func (c *Commands) linkEmails(ctx context.Context) error {
	emails, err := c.Emails.All(ctx)
	if err != nil {
		return err
	}
	return c.Applications.LinkEmails(ctx, mail.ReadUpdates(emails))
}

func (c *Commands) downloadJobs(ctx context.Context) error {
	boards, err := c.Companies.Boards(ctx)
	if err != nil {
		return err
	}
	return c.Runs.Record(ctx, health.Fetch, func() (health.Result, error) {
		fetched := c.JobSites.FetchAll(boards)
		counts := countJobs(fetched)
		if counts.Failed == len(boards) {
			return counts, errors.New("no board could be read: does the internet work?")
		}
		return counts, c.Jobs.Save(ctx, fetched)
	})
}

// readNewPages is for the pages that a search found after the last download. It is no download of
// all jobs, so it does not count as one.
func (c *Commands) readNewPages(ctx context.Context) error {
	boards, err := c.Companies.NewBoards(ctx)
	if err != nil || len(boards) == 0 {
		return err
	}
	return c.Jobs.Save(ctx, c.JobSites.FetchAll(boards))
}

func countJobs(fetched []company.Fetched) (counts health.Result) {
	for _, one := range fetched {
		counts.Found += len(one.Jobs)
		if one.Err != nil {
			counts.Failed++
			fmt.Fprintf(os.Stderr, "skipped %s: %v\n", one.Board.Sponsor.Name, one.Err)
		}
	}
	return counts
}

func (c *Commands) makeBackup(ctx context.Context, w io.Writer) error {
	var file io.ReadCloser
	err := c.Runs.Record(ctx, health.Backup, func() (result health.Result, err error) {
		file, result.Found, err = c.Backups.Make(ctx)
		return result, err
	})
	if err != nil {
		return err
	}
	defer file.Close()
	_, err = io.Copy(w, file)
	return err
}
