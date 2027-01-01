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

const (
	newJobs = 15
	// Downloading all jobs takes minutes, so a second click soon after skips the pages that were just read.
	jobsStayFresh = 12 * time.Hour
)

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

// FindJobs adds the best of the saved jobs to the list, and gives their ids. It downloads nothing.
func (c *Commands) FindJobs(ctx context.Context, roleType string) (ids []string, err error) {
	if err := vacancy.CheckType(roleType); err != nil {
		return nil, err
	}
	err = c.one("jobs", func() (err error) {
		ids, err = c.addJobs(ctx, roleType)
		return err
	})
	return ids, err
}

func (c *Commands) addJobs(ctx context.Context, roleType string) (ids []string, err error) {
	jobs, err := c.Jobs.Open(ctx)
	if err != nil {
		return nil, err
	}
	var added []*application.Application
	err = c.Applications.Update(ctx, func(log *application.Log) error {
		before := len(log.Applications)
		log.AddShown(application.PickMixed(vacancy.OfType(vacancy.Fitting(jobs), roleType), log.Entries(), newJobs), c.Now())
		added = log.Applications[before:]
		return nil
	})
	if err != nil {
		return nil, err
	}
	for _, application := range added {
		ids = append(ids, application.ID)
	}
	return ids, nil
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
