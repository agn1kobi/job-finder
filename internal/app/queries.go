package app

import (
	"context"
	"slices"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
)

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

func (a *App) Status(ctx context.Context) (status Status, err error) {
	if status.Health, err = a.health(ctx); err != nil {
		return status, err
	}
	changes, _, err := a.readEmails(ctx)
	status.Proposed = len(changes)
	return status, err
}

func (a *App) health(ctx context.Context) ([]health.Status, error) {
	histories, err := a.runs.Histories(ctx)
	return health.Report(histories, a.Now()), err
}

func (a *App) Applications(ctx context.Context) ([]Item, error) {
	log, err := a.log.Load(ctx)
	if err != nil {
		return nil, err
	}
	guessed, err := a.companies.GuessedWebsites(ctx)
	if err != nil {
		return nil, err
	}
	emails, err := a.log.CountEmails(ctx)
	if err != nil {
		return nil, err
	}
	var items []Item
	for _, row := range log.Applications {
		item := a.itemOf(row)
		item.Guessed, item.Emails = guessed[row.CompanyID], emails[row.ID]
		items = append(items, item)
	}
	return items, nil
}

func (a *App) Application(ctx context.Context, id string) (Item, error) {
	items, err := a.Applications(ctx)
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

func (a *App) Company(ctx context.Context, id string) (found Company, err error) {
	if found.Company, err = a.companies.Find(ctx, id); err != nil {
		return found, err
	}
	if !found.OnRegister {
		if found.Similar, err = a.companies.Similar(ctx, found.Sponsor.Name); err != nil {
			return found, err
		}
	}
	if found.Jobs, err = a.jobs.OpenAt(ctx, id); err != nil {
		return found, err
	}
	items, err := a.Applications(ctx)
	found.Applications = slices.DeleteFunc(items, func(item Item) bool { return item.Row.CompanyID != found.Sponsor.ID })
	return found, err
}

func (a *App) itemOf(row *application.Application) Item {
	days := application.DaysWaiting(row, a.Now())
	return Item{
		Row: row, Next: row.NextStages(),
		Days: days, Long: row.Stage == application.Applied && days >= longWait, Link: row.Address(),
	}
}

func (a *App) readEmails(ctx context.Context) (changes []*application.Change, unmatched []mail.Update, err error) {
	updates, err := a.log.Updates(ctx)
	if err != nil {
		return nil, nil, err
	}
	log, err := a.log.Load(ctx)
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

func (a *App) Proposals(ctx context.Context) (proposals Proposals, err error) {
	if proposals.Changes, _, err = a.readEmails(ctx); err != nil {
		return proposals, err
	}
	var ids []string
	for _, change := range proposals.Changes {
		for _, update := range change.Updates {
			ids = append(ids, update.Email.ID)
		}
	}
	proposals.Texts, err = a.log.Texts(ctx, ids)
	return proposals, err
}

type History struct {
	App    *application.Application
	Emails []repository.LinkedEmail
}

func (a *App) History(ctx context.Context, id string) (history History, err error) {
	log, err := a.log.Load(ctx)
	if err != nil {
		return history, err
	}
	if history.App, err = log.Find(id); err != nil {
		return history, err
	}
	history.Emails, err = a.log.Emails(ctx, id)
	return history, err
}

type Data struct {
	Health    []health.Status
	Broken    []company.Broken
	Unmatched []mail.Update
	Notes     []company.Note
}

func (a *App) Data(ctx context.Context) (data Data, err error) {
	if data.Health, err = a.health(ctx); err != nil {
		return data, err
	}
	if data.Broken, err = a.jobs.BrokenBoards(ctx); err != nil {
		return data, err
	}
	if data.Notes, err = a.companies.Notes(ctx); err != nil {
		return data, err
	}
	_, data.Unmatched, err = a.readEmails(ctx)
	slices.Reverse(data.Unmatched)
	return data, err
}
