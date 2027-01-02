package company

import (
	"context"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

type Repository interface {
	Find(ctx context.Context, id string) (Company, error)
	Similar(ctx context.Context, name string) ([]vacancy.Sponsor, error)
	Join(ctx context.Context, id, into string) error
	Count(ctx context.Context, search string) (Counts, error)
	List(ctx context.Context, group Group, search string, from, limit int) ([]Company, error)
	OnRegister(ctx context.Context, search string) ([]Company, error)
	SaveLookedAt(ctx context.Context, id string, at *time.Time) error
	BoardsReadBefore(ctx context.Context, moment time.Time) ([]Board, error) // and those that were never read
	GuessedWebsites(ctx context.Context) (map[string]string, error)

	SaveRegister(ctx context.Context, sponsors []vacancy.Sponsor) error
	Searched(ctx context.Context) ([]Searched, error)
	SaveFound(ctx context.Context, found []Found) error
}

type Register interface {
	Sponsors() ([]vacancy.Sponsor, error)
}

type Websites interface {
	Search(sponsors []vacancy.Sponsor) []Found // in the same order
	JobsPageAt(sponsor vacancy.Sponsor, website string) (Board, error)
}

type JobRepository interface {
	Open(ctx context.Context) ([]vacancy.Job, error)
	OpenAt(ctx context.Context, companyIDs ...string) ([]vacancy.Job, error)
	Save(ctx context.Context, fetched []Fetched) error
	DetailsToRead(ctx context.Context, companyIDs []string) ([]vacancy.Job, error) // open, without a date, and not read before
	SaveDetails(ctx context.Context, read []vacancy.Job) error
	Count(ctx context.Context) (health.Result, error) // the open jobs, and the jobs pages that could not be read
}

type JobSites interface {
	FetchAll(boards []Board) []Fetched
	ReadDetails(jobs []vacancy.Job) []vacancy.Job
}
