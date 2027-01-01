// Package query has everything that you can see. It only reads, and only knows the domain.
package query

import (
	"context"
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/letter"
	"github.com/agn1kobi/job-finder/internal/domain/work"
)

type Queries struct {
	Now func() time.Time

	Applications application.Repository
	CompanyStore company.Repository
	Jobs         company.JobRepository
	Runs         health.Repository
	Tasks        work.Repository
	Letters      letter.Repository
}

func (q *Queries) Status(ctx context.Context) (status Status, err error) {
	report, err := q.health(ctx)
	if err != nil {
		return status, err
	}
	status.Health = answerFreshness(report)
	unclear, err := q.Applications.Unclear(ctx)
	status.Unclear = len(unclear)
	return status, err
}

func (q *Queries) health(ctx context.Context) ([]health.Status, error) {
	histories, err := q.Runs.Histories(ctx)
	return health.Report(histories, q.Now()), err
}

// AllApplications leaves out the duplicates: those are in the history of their original.
func (q *Queries) AllApplications(ctx context.Context) ([]Application, error) {
	log, err := q.Applications.Load(ctx)
	if err != nil {
		return nil, err
	}
	return q.answerAll(ctx, log)
}

func (q *Queries) answerAll(ctx context.Context, log *application.Log) ([]Application, error) {
	guessed, err := q.CompanyStore.GuessedWebsites(ctx)
	if err != nil {
		return nil, err
	}
	emails, err := q.Applications.CountEmails(ctx)
	if err != nil {
		return nil, err
	}
	var items []Application
	for _, row := range log.Applications {
		if row.IsDuplicate() {
			continue
		}
		item := answerApplication(row, q.Now())
		item.GuessedWebsite, item.Emails, item.Duplicates = guessed[row.CompanyID], emails[row.ID], len(log.DuplicatesOf(row.ID))
		item.addOthers(row, log)
		items = append(items, item)
	}
	return items, nil
}

func (q *Queries) Application(ctx context.Context, id string) (Application, error) {
	items, err := q.AllApplications(ctx)
	if err != nil {
		return Application{}, err
	}
	i := slices.IndexFunc(items, func(item Application) bool { return item.ID == id })
	if i < 0 {
		return Application{}, application.ErrNotFound
	}
	return items[i], nil
}

func (q *Queries) Company(ctx context.Context, id string) (shown Company, err error) {
	found, err := q.CompanyStore.Find(ctx, id)
	if err != nil {
		return shown, err
	}
	shown = answerCompany(found)
	if shown.Similar, err = q.similar(ctx, found); err != nil {
		return shown, err
	}
	jobs, err := q.Jobs.OpenAt(ctx, id)
	if err != nil {
		return shown, err
	}
	for _, job := range jobs {
		shown.Jobs = append(shown.Jobs, answerJob(job))
	}
	items, err := q.AllApplications(ctx)
	shown.Applications = slices.DeleteFunc(items, func(item Application) bool { return item.CompanyID != shown.ID })
	return shown, err
}

func (q *Queries) similar(ctx context.Context, to company.Company) (shown []Sponsor, err error) {
	if to.OnRegister {
		return nil, nil
	}
	sponsors, err := q.CompanyStore.Similar(ctx, to.Sponsor.Name)
	for _, sponsor := range sponsors {
		shown = append(shown, Sponsor(sponsor))
	}
	return shown, err
}

// UnclearEmails wait until you say which application they are about.
func (q *Queries) UnclearEmails(ctx context.Context) (shown []UnclearEmail, err error) {
	unclear, err := q.Applications.Unclear(ctx)
	if err != nil {
		return nil, err
	}
	log, err := q.Applications.Load(ctx)
	if err != nil {
		return nil, err
	}
	for _, update := range unclear {
		shown = append(shown, answerUnclear(update, log.AtCompany(update.Company)))
	}
	return shown, nil
}

func (q *Queries) History(ctx context.Context, id string) (history History, err error) {
	if history.Application, err = q.Application(ctx, id); err != nil {
		return history, err
	}
	log, err := q.Applications.Load(ctx)
	if err != nil {
		return history, err
	}
	for _, duplicate := range log.DuplicatesOf(id) {
		history.Duplicates = append(history.Duplicates, answerApplication(duplicate, q.Now()))
	}
	emails, err := q.Applications.Emails(ctx, id)
	for _, email := range emails {
		history.Emails = append(history.Emails, Email{email.ID, email.SentAt.UTC(), email.FromName, email.Subject, email.Result})
	}
	return history, err
}
