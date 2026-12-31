package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/domain/health"
)

type Runs struct {
	pool *pgxpool.Pool
}

func NewRuns(pool *pgxpool.Pool) *Runs {
	return &Runs{pool: pool}
}

func (s *Runs) Record(ctx context.Context, command health.Command, download func() (health.Result, error)) error {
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

func (s *Runs) Histories(ctx context.Context) (map[health.Command]health.History, error) {
	histories := map[health.Command]health.History{}
	for _, command := range health.Commands {
		history, err := s.History(ctx, command)
		if err != nil {
			return nil, err
		}
		histories[command] = history
	}
	return histories, nil
}

func (s *Runs) History(ctx context.Context, command health.Command) (history health.History, err error) {
	const query = "SELECT finished_at, found, failed, problem FROM runs WHERE command = $1 "
	if history.Last, err = s.runs(ctx, query+"ORDER BY id DESC LIMIT 1", command); err != nil {
		return history, err
	}
	history.Worked, err = s.runs(ctx, query+"AND problem = '' ORDER BY id DESC LIMIT 2", command)
	return history, err
}

func (s *Runs) runs(ctx context.Context, query string, command health.Command) ([]health.Run, error) {
	rows, err := s.pool.Query(ctx, query, command)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[health.Run])
}
