// Package command has everything that changes something. It only knows the domain, also for what it
// needs from the outside.
package command

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/backup"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/domain/work"
)

type Commands struct {
	Now func() time.Time

	Applications application.Repository
	Companies    company.Repository
	Jobs         company.JobRepository
	Emails       mail.Repository
	Runs         health.Repository
	Tasks        work.Repository

	Inbox    mail.Inbox
	JobSites company.JobSites
	Register company.Register
	Websites company.Websites
	Backups  backup.Maker
	Queue    work.Queue

	working sync.Map
}

var ErrBusy = errors.New("the last click is still being worked on")

// one keeps a double click from downloading everything twice.
func (c *Commands) one(name string, do func() error) error {
	if _, busy := c.working.LoadOrStore(name, true); busy {
		return ErrBusy
	}
	defer c.working.Delete(name)
	return do()
}

// Downloading all jobs takes minutes, so a second click soon after skips the pages that were just read.
const jobsStayFresh = 12 * time.Hour

func (c *Commands) CheckEmail(ctx context.Context, progress Progress) (added int, err error) {
	err = c.one("email", func() (err error) {
		added, err = c.downloadEmails(ctx, progress)
		return err
	})
	return added, err
}

// RefreshJobs downloads the jobs that are old. It starts nothing new after the limit, and then more is
// true: call it again to go on.
func (c *Commands) RefreshJobs(ctx context.Context, limit time.Duration, progress Progress) (more bool, err error) {
	err = c.one("refresh", func() (err error) {
		more, err = c.downloadJobs(ctx, c.Now().Add(limit), progress)
		return err
	})
	return more, err
}

// Search is for jobs of every type without a RoleType, and for jobs with a date unless it is Undated.
type Search struct {
	RoleType string
	Undated  bool
}

// FindJobs adds the best of the new jobs to the list, and gives their ids. It reads only the jobs pages of
// the jobs that it picks, to be sure that those are still open.
func (c *Commands) FindJobs(ctx context.Context, search Search) (ids []string, err error) {
	if err := vacancy.CheckType(search.RoleType); err != nil {
		return nil, err
	}
	err = c.one("jobs", func() (err error) {
		ids, err = c.addJobs(ctx, search)
		return err
	})
	return ids, err
}

func (c *Commands) Backup(ctx context.Context, w io.Writer) error {
	return c.one("backup", func() error { return c.makeBackup(ctx, w) })
}

func (c *Commands) MoveTo(ctx context.Context, id, stage string) error {
	return c.Applications.Update(ctx, func(log *application.Log) error {
		row, err := log.Find(id)
		if err != nil {
			return err
		}
		return row.MoveTo(application.Stage(stage), c.Now())
	})
}

// LookedAt remembers that you looked at the jobs of a company by hand, or forgets it again.
func (c *Commands) LookedAt(ctx context.Context, id string, looked bool) error {
	if !looked {
		return c.Companies.SaveLookedAt(ctx, id, nil)
	}
	now := c.Now()
	return c.Companies.SaveLookedAt(ctx, id, &now)
}

func (c *Commands) JoinCompany(ctx context.Context, id, into string) error {
	return c.Companies.Join(ctx, id, into)
}

func (c *Commands) IgnoreEmail(ctx context.Context, id string) error {
	return c.Applications.Ignore(ctx, id)
}
