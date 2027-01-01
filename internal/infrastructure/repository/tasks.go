package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/domain/work"
)

type Tasks struct {
	pool *pgxpool.Pool
}

func NewTasks(pool *pgxpool.Pool) *Tasks {
	return &Tasks{pool: pool}
}

const taskColumns = "id, kind, part, tries, done, total, found, problem, started_at, touched_at, finished_at, waiting, role_type"

func (s *Tasks) Start(ctx context.Context, kind work.Kind, roleType string) (task work.Task, isNew bool, err error) {
	task, err = s.one(ctx, "INSERT INTO tasks (kind, role_type) VALUES ($1, $2) ON CONFLICT DO NOTHING RETURNING "+taskColumns, kind, roleType)
	if !errors.Is(err, work.ErrNotFound) {
		return task, err == nil, err
	}
	task, err = s.one(ctx, "SELECT "+taskColumns+" FROM tasks WHERE kind = $1 AND finished_at IS NULL", kind)
	return task, false, err
}

func (s *Tasks) Find(ctx context.Context, id string) (work.Task, error) {
	return s.one(ctx, "SELECT "+taskColumns+" FROM tasks WHERE id::text = $1", id)
}

func (s *Tasks) one(ctx context.Context, query string, values ...any) (work.Task, error) {
	rows, err := s.pool.Query(ctx, query, values...)
	if err != nil {
		return work.Task{}, err
	}
	task, err := pgx.CollectExactlyOneRow(rows, pgx.RowToStructByPos[work.Task])
	if errors.Is(err, pgx.ErrNoRows) {
		return task, work.ErrNotFound
	}
	return task, err
}

// Save also works when the time for the request is up, because then the problem must still be stored.
func (s *Tasks) Save(ctx context.Context, t work.Task) error {
	_, err := s.pool.Exec(context.WithoutCancel(ctx), `
		UPDATE tasks SET part = $2, tries = $3, done = $4, total = $5, found = $6, problem = $7, finished_at = $8, waiting = $9, touched_at = now()
		WHERE id = $1`, t.ID, t.Part, t.Tries, t.Done, t.Total, t.Found, t.Problem, t.FinishedAt, t.Waiting)
	return err
}

func (s *Tasks) Latest(ctx context.Context) ([]work.Task, error) {
	rows, err := s.pool.Query(ctx, "SELECT DISTINCT ON (kind) "+taskColumns+" FROM tasks ORDER BY kind, id DESC")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[work.Task])
}
