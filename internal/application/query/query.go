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
)

type Queries struct {
	Now func() time.Time

	Applications application.Repository
	Companies    company.Repository
	Jobs         company.JobRepository
	Runs         health.Repository
}

func (q *Queries) Status(ctx context.Context) (status Status, err error) {
	report, err := q.health(ctx)
	if err != nil {
		return status, err
	}
	status.Health = answerFreshness(report)
	changes, _, err := q.readEmails(ctx)
	status.Proposed = len(changes)
	return status, err
}

func (q *Queries) health(ctx context.Context) ([]health.Status, error) {
	histories, err := q.Runs.Histories(ctx)
	return health.Report(histories, q.Now()), err
}

func (q *Queries) AllApplications(ctx context.Context) ([]Application, error) {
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
	var items []Application
	for _, row := range log.Applications {
		item := answerApplication(row, q.Now())
		item.GuessedWebsite, item.Emails = guessed[row.CompanyID], emails[row.ID]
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
	found, err := q.Companies.Find(ctx, id)
	if err != nil {
		return shown, err
	}
	shown = Company{
		Sponsor: Sponsor(found.Sponsor), OtherNames: found.OtherNames, OnRegister: found.OnRegister, Website: found.Website, WebsiteIsGuess: found.WebsiteIsGuess(),
		Note: found.Note, JobsPage: answerJobsPage(found),
	}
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
	sponsors, err := q.Companies.Similar(ctx, to.Sponsor.Name)
	for _, sponsor := range sponsors {
		shown = append(shown, Sponsor(sponsor))
	}
	return shown, err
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

func (q *Queries) Proposals(ctx context.Context) (proposals []Proposal, err error) {
	changes, _, err := q.readEmails(ctx)
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, change := range changes {
		for _, update := range change.Updates {
			ids = append(ids, update.Email.ID)
		}
	}
	texts, err := q.Applications.Texts(ctx, ids)
	for _, change := range changes {
		proposals = append(proposals, answerProposal(change, texts))
	}
	return proposals, err
}

func (q *Queries) History(ctx context.Context, id string) (history History, err error) {
	if history.Application, err = q.Application(ctx, id); err != nil {
		return history, err
	}
	emails, err := q.Applications.Emails(ctx, id)
	for _, email := range emails {
		history.Emails = append(history.Emails, Email{email.ID, email.SentAt.UTC(), email.FromName, email.Subject, email.Result})
	}
	return history, err
}

func (q *Queries) Data(ctx context.Context) (data Data, err error) {
	report, err := q.health(ctx)
	if err != nil {
		return data, err
	}
	data.Health = answerFreshness(report)
	broken, err := q.Jobs.BrokenBoards(ctx)
	if err != nil {
		return data, err
	}
	for _, page := range broken {
		data.Broken = append(data.Broken, BrokenPage{page.Sponsor.Name, page.Address(), page.Before, page.Problem, page.Since.UTC()})
	}
	notes, err := q.Companies.Notes(ctx)
	if err != nil {
		return data, err
	}
	for _, note := range notes {
		data.Notes = append(data.Notes, CompanyNote{note.Company, note.Text})
	}
	_, unmatched, err := q.readEmails(ctx)
	for _, update := range slices.Backward(unmatched) {
		data.Unmatched = append(data.Unmatched, UnmatchedEmail{answerEmail(update), update.Company})
	}
	return data, err
}
