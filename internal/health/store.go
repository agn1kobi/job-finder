// Websites change without telling us. Without this, jobs would silently stop to appear.
package health

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Command string

const (
	Sync     Command = "sync"
	Fetch    Command = "fetch"
	Register Command = "register"
	Backup   Command = "backup"
)

type Result struct {
	Found  int
	Failed int
}

type run struct {
	FinishedAt time.Time
	Found      int
	Failed     int
	Problem    string
}

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Record(ctx context.Context, command Command, download func() (Result, error)) error {
	started := time.Now()
	result, err := download()
	problem := ""
	if err != nil {
		problem = err.Error()
	}
	// Also when the time was up, because then you want to read why.
	_, saveErr := s.pool.Exec(context.WithoutCancel(ctx), `
		INSERT INTO runs (command, started_at, finished_at, found, failed, problem)
		VALUES ($1, $2, $3, $4, $5, $6)`, command, started, time.Now(), result.Found, result.Failed, problem)
	return errors.Join(err, saveErr)
}

func (s *Store) IsFresh(ctx context.Context, command Command, maxAge time.Duration, now time.Time) (bool, error) {
	_, worked, err := s.history(ctx, command)
	return len(worked) > 0 && now.Sub(worked[0].FinishedAt) <= maxAge, err
}

func (s *Store) history(ctx context.Context, command Command) (last, worked []run, err error) {
	const query = "SELECT finished_at, found, failed, problem FROM runs WHERE command = $1 "
	if last, err = s.runs(ctx, query+"ORDER BY id DESC LIMIT 1", command); err != nil {
		return nil, nil, err
	}
	worked, err = s.runs(ctx, query+"AND problem = '' ORDER BY id DESC LIMIT 2", command)
	return last, worked, err
}

func (s *Store) runs(ctx context.Context, query string, command Command) ([]run, error) {
	rows, err := s.pool.Query(ctx, query, command)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[run])
}
