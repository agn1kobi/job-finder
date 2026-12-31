package app

import (
	"context"
	"io"
	"time"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

const (
	newJobs = 15
	// Downloading all jobs takes a minute, so a second click soon after uses the same ones.
	jobsStayFresh = 12 * time.Hour
)

func (a *App) CheckEmail(ctx context.Context, progress inbox.Progress) (added int, err error) {
	err = a.one(func() (err error) {
		added, err = a.collector.Email(ctx, progress)
		return err
	})
	return added, err
}

func (a *App) FindJobs(ctx context.Context) (ids []string, err error) {
	err = a.one(func() (err error) {
		if err := a.refreshJobs(ctx); err != nil {
			return err
		}
		ids, err = a.addJobs(ctx)
		return err
	})
	return ids, err
}

func (a *App) refreshJobs(ctx context.Context) error {
	fresh, err := a.health.IsFresh(ctx, health.Fetch, jobsStayFresh, a.Now())
	if err != nil || fresh {
		return err
	}
	_, err = a.collector.Jobs(ctx)
	return err
}

func (a *App) addJobs(ctx context.Context) (ids []string, err error) {
	jobs, err := a.wantedJobs(ctx)
	if err != nil {
		return nil, err
	}
	var added []*applog.Application
	err = a.log.Update(ctx, func(log *applog.Log) error {
		before := len(log.Applications)
		log.AddShown(applog.PickMixed(jobs, log.Entries(), newJobs), a.Now())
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

func (a *App) wantedJobs(ctx context.Context) ([]vacancy.Job, error) {
	jobs, err := a.jobs.Open(ctx)
	if err != nil {
		return nil, err
	}
	notes, err := a.companies.Notes(ctx)
	if err != nil {
		return nil, err
	}
	var avoid []string
	for _, note := range notes {
		if note.Avoid {
			avoid = append(avoid, note.Company)
		}
	}
	return vacancy.WithoutCompanies(vacancy.Fitting(jobs), avoid), nil
}

func (a *App) Backup(ctx context.Context, w io.Writer) error {
	return a.one(func() error { return a.collector.Backup(ctx, w) })
}

func (a *App) MoveTo(ctx context.Context, id string, stage applog.Stage) (changed *applog.Application, err error) {
	err = a.log.Update(ctx, func(log *applog.Log) (err error) {
		if changed, err = log.Find(id); err != nil {
			return err
		}
		return changed.MoveTo(stage, a.Now())
	})
	return changed, err
}

func (a *App) AcceptEmails(ctx context.Context, ids []string) (*applog.Application, error) {
	return a.log.Accept(ctx, ids)
}

func (a *App) RejectEmails(ctx context.Context, ids []string) error {
	return a.log.Reject(ctx, ids)
}
