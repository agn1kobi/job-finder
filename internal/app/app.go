// Package app is everything you can do and see, without knowing about web pages.
package app

import (
	"context"
	"errors"
	"io"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/company"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/search"
)

type Collector interface {
	Email(ctx context.Context, progress inbox.Progress) (added int, err error)
	Jobs(ctx context.Context) (health.Result, error)
	Backup(ctx context.Context, w io.Writer) error
}

type App struct {
	Now func() time.Time

	log       *repository.Applications
	companies *company.Store
	search    *search.Store
	health    *health.Store
	jobs      *joblist.Store
	collector Collector
	working   sync.Mutex
}

func New(pool *pgxpool.Pool, collector Collector) *App {
	return &App{
		Now: time.Now, collector: collector,
		log: repository.NewApplications(pool), companies: company.NewStore(pool), search: search.NewStore(pool), jobs: joblist.NewStore(pool), health: health.NewStore(pool),
	}
}

var ErrBusy = errors.New("the last click is still being worked on")

// one keeps a double click from downloading everything twice.
func (a *App) one(work func() error) error {
	if !a.working.TryLock() {
		return ErrBusy
	}
	defer a.working.Unlock()
	return work()
}
