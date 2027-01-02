package command

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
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
		return health.Result{Found: added}, c.readEmails(ctx)
	})
	return added, err
}

func (c *Commands) readEmails(ctx context.Context) error {
	emails, err := c.Emails.All(ctx)
	if err != nil {
		return err
	}
	if err := c.Applications.ReadEmails(ctx, mail.ReadUpdates(emails)); err != nil {
		return err
	}
	return c.Applications.Update(ctx, func(log *application.Log) error {
		log.RejectSilent(c.Now())
		return nil
	})
}

// Each part is saved before the next one starts, so that not all jobs are in memory together.
const boardsTogether = 200

func (c *Commands) downloadJobs(ctx context.Context, end time.Time, progress Progress) (more bool, err error) {
	boards, err := c.Companies.BoardsReadBefore(ctx, c.Now().Add(-jobsStayFresh))
	if err != nil || len(boards) == 0 {
		return false, err
	}
	done := 0
	for part := range slices.Chunk(boards, boardsTogether) {
		if c.Now().After(end) {
			return true, nil
		}
		if err := c.downloadPart(ctx, part); err != nil {
			return false, c.Runs.Record(ctx, health.Fetch, func() (health.Result, error) { return health.Result{}, err })
		}
		done += len(part)
		if err := progress(done, len(boards)); err != nil {
			return false, err
		}
	}
	return false, c.Runs.Record(ctx, health.Fetch, func() (health.Result, error) { return c.Jobs.Count(ctx) })
}

// A few pages that fail are saved as broken, but when a lot of them fail together it is the internet.
const tooManyToBeBroken = 20

func (c *Commands) downloadPart(ctx context.Context, boards []company.Board) error {
	fetched, failed := c.fetch(boards)
	if failed == len(boards) && failed >= tooManyToBeBroken {
		return errors.New("no jobs page could be read: does the internet work?")
	}
	if err := c.Jobs.Save(ctx, fetched); err != nil {
		return err
	}
	return c.readDetails(ctx, boards)
}

// readDetails opens only the pages of jobs that could be picked, because reading all of them takes too long.
func (c *Commands) readDetails(ctx context.Context, boards []company.Board) error {
	var ids []string
	for _, board := range boards {
		ids = append(ids, board.Sponsor.ID)
	}
	undated, err := c.Jobs.DetailsToRead(ctx, ids)
	if err != nil {
		return err
	}
	return c.Jobs.SaveDetails(ctx, c.JobSites.ReadDetails(vacancy.CouldFit(undated)))
}

func (c *Commands) fetch(boards []company.Board) (fetched []company.Fetched, failed int) {
	fetched = c.JobSites.FetchAll(boards)
	for _, one := range fetched {
		if one.Err != nil {
			failed++
			fmt.Fprintf(os.Stderr, "skipped %s: %v\n", one.Board.Sponsor.Name, one.Err)
		}
	}
	return fetched, failed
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
