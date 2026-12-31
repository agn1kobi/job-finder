package applog

import (
	"context"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) Load(ctx context.Context) (*Log, error) {
	return load(ctx, s.pool)
}

func (s *Store) Update(ctx context.Context, change func(*Log) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "LOCK TABLE applications IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		log, err := load(ctx, tx)
		if err != nil {
			return err
		}
		before := map[int64]Application{}
		for _, app := range log.Applications {
			before[app.ID] = *app
		}
		if err := change(log); err != nil {
			return err
		}
		return saveChanged(ctx, tx, log, before)
	})
}

func saveChanged(ctx context.Context, tx pgx.Tx, log *Log, before map[int64]Application) error {
	for _, app := range log.Applications {
		if *app == before[app.ID] {
			continue
		}
		if err := save(ctx, tx, app); err != nil {
			return fmt.Errorf("save %s: %s: %w", app.Company, app.Role, err)
		}
	}
	return nil
}

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

func load(ctx context.Context, db querier) (*Log, error) {
	rows, err := db.Query(ctx, `
		SELECT id, company, role, kvk, coalesce(to_char(first_shown, 'YYYY-MM-DD'), '') AS first_shown,
			status, coalesce(to_char(date_applied, 'YYYY-MM-DD'), '') AS date_applied, note,
			result, coalesce(to_char(result_date, 'YYYY-MM-DD'), '') AS result_date,
			coalesce(to_char(result_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), '') AS result_at
		FROM applications ORDER BY id`)
	if err != nil {
		return nil, err
	}
	apps, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Application])
	return &Log{Applications: apps}, err
}

func save(ctx context.Context, tx pgx.Tx, app *Application) error {
	args := pgx.NamedArgs{
		"id": app.ID, "company": app.Company, "role": app.Role, "kvk": app.KvK, "first_shown": app.FirstShown,
		"status": app.Status, "date_applied": app.DateApplied, "note": app.Note,
		"result": app.Result, "result_date": app.ResultDate, "result_at": app.ResultAt,
	}
	if app.ID == 0 {
		return tx.QueryRow(ctx, `
			INSERT INTO applications (company, role, kvk, first_shown, status, date_applied, note, result, result_date, result_at)
			VALUES (@company, @role, @kvk, nullif(@first_shown, '')::date, @status,
				nullif(@date_applied, '')::date, @note, @result, nullif(@result_date, '')::date, nullif(@result_at, '')::timestamptz)
			RETURNING id`, args).Scan(&app.ID)
	}
	_, err := tx.Exec(ctx, `
		UPDATE applications SET company = @company, role = @role, kvk = @kvk,
			first_shown = nullif(@first_shown, '')::date, status = @status,
			date_applied = nullif(@date_applied, '')::date, note = @note,
			result = @result, result_date = nullif(@result_date, '')::date, result_at = nullif(@result_at, '')::timestamptz
		WHERE id = @id`, args)
	return err
}

func (s *Store) Flag(ctx context.Context, id int64, problem string) error {
	added, err := s.pool.Exec(ctx, `
		INSERT INTO flags (application_id, status, result, problem)
		SELECT id, status, result, $2 FROM applications WHERE id = $1`, id, problem)
	if err == nil && added.RowsAffected() == 0 {
		return ErrNotFound
	}
	return err
}

var ErrNotFound = errors.New("this application does not exist")

func (log *Log) Find(id int64) (*Application, error) {
	for _, app := range log.Applications {
		if app.ID == id {
			return app, nil
		}
	}
	return nil, ErrNotFound
}
