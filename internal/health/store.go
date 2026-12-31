// Package health remembers how each download went, and says when the data is
// old or looks wrong. Websites change without telling us: without this, jobs
// would silently stop to appear.
package health

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Command is a command that downloads something.
type Command string

const (
	Sync     Command = "sync"
	Fetch    Command = "fetch"
	Register Command = "register"
	Backup   Command = "backup"
)

// Result is what one download gave.
type Result struct {
	Found  int
	Failed int // pages that could not be read
}

// run is a line of the runs table.
type run struct {
	FinishedAt time.Time
	Found      int
	Failed     int
	Problem    string
}

// Store keeps the runs in the database.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore returns the runs in a database.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Record does the download and remembers how it went. It returns the error of
// the download, so a caller handles that as if Record was not there.
func (s *Store) Record(ctx context.Context, command Command, download func() (Result, error)) error {
	started := time.Now()
	result, err := download()
	problem := ""
	if err != nil {
		problem = err.Error()
	}
	_, saveErr := s.pool.Exec(ctx, `
		INSERT INTO runs (command, started_at, finished_at, found, failed, problem)
		VALUES ($1, $2, $3, $4, $5, $6)`, command, started, time.Now(), result.Found, result.Failed, problem)
	return errors.Join(err, saveErr)
}

// history returns the last run of a command, and the last two that worked,
// newest first.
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
