package company

import (
	"context"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

type Repository interface {
	Find(ctx context.Context, id string) (Company, error)
	Similar(ctx context.Context, name string) ([]vacancy.Sponsor, error)
	Join(ctx context.Context, id, into string) error
	Count(ctx context.Context, search string) (Counts, error)
	List(ctx context.Context, group Group, search string, from, limit int) ([]Company, error)
	Boards(ctx context.Context) ([]Board, error)
	GuessedWebsites(ctx context.Context) (map[string]string, error)
	Notes(ctx context.Context) ([]Note, error)

	SaveRegister(ctx context.Context, sponsors []vacancy.Sponsor) error
	Unchecked(ctx context.Context) ([]vacancy.Sponsor, error)
	SaveFound(ctx context.Context, found []Found) error
}

type Register interface {
	Sponsors() ([]vacancy.Sponsor, error)
}

type Websites interface {
	Search(sponsors []vacancy.Sponsor) []Found
}

type JobRepository interface {
	Open(ctx context.Context) ([]vacancy.Job, error)
	OpenAt(ctx context.Context, companyIDs ...string) ([]vacancy.Job, error)
	Save(ctx context.Context, fetched []Fetched) error
	BrokenBoards(ctx context.Context) ([]BrokenBoard, error)
}

type JobSites interface {
	FetchAll(boards []Board) []Fetched
}
