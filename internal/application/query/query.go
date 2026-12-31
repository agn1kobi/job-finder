// Package query has everything that you can see. It only reads, and only knows the domain.
package query

import (
	"context"
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

type Queries struct {
	Now func() time.Time

	Applications application.Repository
	Companies    company.Repository
	Jobs         company.JobRepository
	Runs         health.Repository
}

const longWait = 30

type Item struct {
	Row     *application.Application
	Days    int
	Long    bool
	Link    string
	Guessed string
	Next    []application.Stage
	Emails  int
}

type Status struct {
	Health   []health.Status
	Proposed int
}

func (q *Queries) Status(ctx context.Context) (status Status, err error) {
	if status.Health, err = q.health(ctx); err != nil {
		return status, err
	}
	changes, _, err := q.readEmails(ctx)
	status.Proposed = len(changes)
	return status, err
}

func (q *Queries) health(ctx context.Context) ([]health.Status, error) {
	histories, err := q.Runs.Histories(ctx)
	return health.Report(histories, q.Now()), err
}

func (q *Queries) AllApplications(ctx context.Context) ([]Item, error) {
	log, err := q.Applications.Load(ctx)
	if err != nil {
		return nil, err
	}
	guessed, err := q.Companies.GuessedWebsites(ctx)
	if err != nil {
		return nil, err
	}
	emails, err := q.Applications.CountEmails(ctx)
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, row := range log.Applications {
		item := q.itemOf(row)
		item.Guessed, item.Emails = guessed[row.CompanyID], emails[row.ID]
		items = append(items, item)
	}
	return items, nil
}

func (q *Queries) Application(ctx context.Context, id string) (Item, error) {
	items, err := q.AllApplications(ctx)
	if err != nil {
		return Item{}, err
	}
	i := slices.IndexFunc(items, func(item Item) bool { return item.Row.ID == id })
	if i < 0 {
		return Item{}, application.ErrNotFound
	}
	return items[i], nil
}

type Company struct {
	company.Company
	Jobs         []vacancy.Job
	Applications []Item
	Similar      []vacancy.Sponsor // on the register, when this one is not
}

func (q *Queries) Company(ctx context.Context, id string) (found Company, err error) {
	if found.Company, err = q.Companies.Find(ctx, id); err != nil {
		return found, err
	}
	if !found.OnRegister {
		if found.Similar, err = q.Companies.Similar(ctx, found.Sponsor.Name); err != nil {
			return found, err
		}
	}
	if found.Jobs, err = q.Jobs.OpenAt(ctx, id); err != nil {
		return found, err
	}
	items, err := q.AllApplications(ctx)
	found.Applications = slices.DeleteFunc(items, func(item Item) bool { return item.Row.CompanyID != found.Sponsor.ID })
	return found, err
}

func (q *Queries) itemOf(row *application.Application) Item {
	days := application.DaysWaiting(row, q.Now())
	return Item{
		Row: row, Next: row.NextStages(),
		Days: days, Long: row.Stage == application.Applied && days >= longWait, Link: row.Address(),
	}
}

func (q *Queries) readEmails(ctx context.Context) (changes []*application.Change, unmatched []mail.Update, err error) {
	updates, err := q.Applications.Updates(ctx)
	if err != nil {
		return nil, nil, err
	}
	log, err := q.Applications.Load(ctx)
	if err != nil {
		return nil, nil, err
	}
	changes, unmatched = log.Apply(updates)
	return changes, unmatched, nil
}

type Proposals struct {
	Changes []*application.Change
	Texts   map[string]string
}

func (q *Queries) Proposals(ctx context.Context) (proposals Proposals, err error) {
	if proposals.Changes, _, err = q.readEmails(ctx); err != nil {
		return proposals, err
	}
	var ids []string
	for _, change := range proposals.Changes {
		for _, update := range change.Updates {
			ids = append(ids, update.Email.ID)
		}
	}
	proposals.Texts, err = q.Applications.Texts(ctx, ids)
	return proposals, err
}

type History struct {
	App    *application.Application
	Emails []mail.Linked
}

func (q *Queries) History(ctx context.Context, id string) (history History, err error) {
	log, err := q.Applications.Load(ctx)
	if err != nil {
		return history, err
	}
	if history.App, err = log.Find(id); err != nil {
		return history, err
	}
	history.Emails, err = q.Applications.Emails(ctx, id)
	return history, err
}

type Data struct {
	Health    []health.Status
	Broken    []company.Broken
	Unmatched []mail.Update
	Notes     []company.Note
}

func (q *Queries) Data(ctx context.Context) (data Data, err error) {
	if data.Health, err = q.health(ctx); err != nil {
		return data, err
	}
	if data.Broken, err = q.Jobs.BrokenBoards(ctx); err != nil {
		return data, err
	}
	if data.Notes, err = q.Companies.Notes(ctx); err != nil {
		return data, err
	}
	_, data.Unmatched, err = q.readEmails(ctx)
	slices.Reverse(data.Unmatched)
	return data, err
}
