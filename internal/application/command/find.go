package command

import (
	"context"
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

const (
	newJobs      = 15
	staysChecked = time.Hour
	// A job that is gone makes room for another one, which must be checked too.
	maxChecks = 3
)

func (s Search) pick(jobs []vacancy.Job, log []application.Entry, now time.Time) []vacancy.Job {
	if s.Undated {
		return application.PickUndated(jobs, log, newJobs)
	}
	return application.PickNew(jobs, log, newJobs, now)
}

func (c *Commands) addJobs(ctx context.Context, search Search) (ids []string, err error) {
	jobs, err := c.checkedJobs(ctx, search)
	if err != nil {
		return nil, err
	}
	var added []*application.Application
	err = c.Applications.Update(ctx, func(log *application.Log) error {
		before := len(log.Applications)
		log.AddShown(search.pick(jobs, log.Entries(), c.Now()), c.Now())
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

// checkedJobs has every job that can be picked, and reads the pages of the ones that will be.
func (c *Commands) checkedJobs(ctx context.Context, search Search) ([]vacancy.Job, error) {
	saved, err := c.Jobs.Open(ctx)
	if err != nil {
		return nil, err
	}
	log, err := c.Applications.Load(ctx)
	if err != nil {
		return nil, err
	}
	unchecked, err := c.uncheckedBoards(ctx)
	if err != nil {
		return nil, err
	}
	jobs := vacancy.OfType(vacancy.Fitting(saved), search.RoleType)
	for range maxChecks {
		boards := boardsOf(search.pick(jobs, log.Entries(), c.Now()), unchecked)
		if len(boards) == 0 {
			break
		}
		open, err := c.readAgain(ctx, boards)
		if err != nil {
			return nil, err
		}
		for _, board := range boards {
			jobs = withoutCompany(jobs, board.Sponsor.ID)
			delete(unchecked, board.Sponsor.ID)
		}
		jobs = append(jobs, vacancy.OfType(vacancy.Fitting(open), search.RoleType)...)
	}
	return slices.DeleteFunc(jobs, func(job vacancy.Job) bool { return isUnchecked(job, unchecked) }), nil
}

func (c *Commands) uncheckedBoards(ctx context.Context) (map[string]company.Board, error) {
	boards, err := c.Companies.BoardsReadBefore(ctx, c.Now().Add(-staysChecked))
	byCompany := map[string]company.Board{}
	for _, board := range boards {
		byCompany[board.Sponsor.ID] = board
	}
	return byCompany, err
}

func isUnchecked(job vacancy.Job, unchecked map[string]company.Board) bool {
	_, found := unchecked[job.CompanyID]
	return found
}

func boardsOf(jobs []vacancy.Job, unchecked map[string]company.Board) (boards []company.Board) {
	added := map[string]bool{}
	for _, job := range jobs {
		if isUnchecked(job, unchecked) && !added[job.CompanyID] {
			added[job.CompanyID] = true
			boards = append(boards, unchecked[job.CompanyID])
		}
	}
	return boards
}

func withoutCompany(jobs []vacancy.Job, id string) []vacancy.Job {
	return slices.DeleteFunc(jobs, func(job vacancy.Job) bool { return job.CompanyID == id })
}

// readAgain leaves out the companies of which the page cannot be read now, because nobody knows whether
// their jobs are still open.
func (c *Commands) readAgain(ctx context.Context, boards []company.Board) ([]vacancy.Job, error) {
	fetched, _ := c.fetch(boards)
	if err := c.Jobs.Save(ctx, fetched); err != nil {
		return nil, err
	}
	var ids []string
	for _, one := range fetched {
		if one.Err == nil {
			ids = append(ids, one.Board.Sponsor.ID)
		}
	}
	return c.Jobs.OpenAt(ctx, ids...)
}

// UndatedLeft counts the jobs without a date that are not in the list yet.
func (c *Commands) UndatedLeft(ctx context.Context, roleType string) (int, error) {
	saved, err := c.Jobs.Open(ctx)
	if err != nil {
		return 0, err
	}
	log, err := c.Applications.Load(ctx)
	if err != nil {
		return 0, err
	}
	jobs := vacancy.OfType(vacancy.Fitting(saved), roleType)
	return len(application.PickUndated(jobs, log.Entries(), len(jobs))), nil
}
