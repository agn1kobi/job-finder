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
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return update(ctx, tx, change) })
}

func update(ctx context.Context, tx pgx.Tx, change func(*Log) error) error {
	if _, err := tx.Exec(ctx, "LOCK TABLE applications IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		return err
	}
	log, err := load(ctx, tx)
	if err != nil {
		return err
	}
	before := map[string]Application{}
	for _, app := range log.Applications {
		before[app.ID] = *app
	}
	if err := change(log); err != nil {
		return err
	}
	return saveChanged(ctx, tx, log, before)
}

func saveChanged(ctx context.Context, tx pgx.Tx, log *Log, before map[string]Application) error {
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
		SELECT applications.id, company, applications.role, coalesce(applications.company_id::text, '') AS company_id, coalesce(job_id::text, '') AS job_id,
			coalesce(url, '') AS link, coalesce(to_char(first_shown, 'YYYY-MM-DD'), '') AS first_shown,
			stage, coalesce(to_char(stage_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), '') AS stage_at,
			coalesce(to_char(date_applied, 'YYYY-MM-DD'), '') AS date_applied, note
		FROM applications LEFT JOIN jobs ON jobs.id = job_id ORDER BY applications.id`)
	if err != nil {
		return nil, err
	}
	apps, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[Application])
	return &Log{Applications: apps}, err
}

func save(ctx context.Context, tx pgx.Tx, app *Application) (err error) {
	if app.CompanyID == "" {
		if app.CompanyID, err = companyNamed(ctx, tx, app.Company); err != nil {
			return err
		}
	}
	args := pgx.NamedArgs{
		"id": app.ID, "company": app.Company, "role": app.Role, "company_id": app.CompanyID, "job_id": app.JobID, "first_shown": app.FirstShown,
		"stage": app.Stage, "stage_at": app.StageAt, "date_applied": app.DateApplied, "note": app.Note,
	}
	if app.ID == "" {
		return tx.QueryRow(ctx, `
			INSERT INTO applications (company, role, company_id, job_id, first_shown, stage, stage_at, date_applied, note)
			VALUES (@company, @role, nullif(@company_id, '')::uuid, nullif(@job_id, '')::uuid, nullif(@first_shown, '')::date, @stage,
				nullif(@stage_at, '')::timestamptz, nullif(@date_applied, '')::date, @note)
			RETURNING id`, args).Scan(&app.ID)
	}
	_, err = tx.Exec(ctx, `
		UPDATE applications SET company = @company, role = @role, company_id = nullif(@company_id, '')::uuid, job_id = nullif(@job_id, '')::uuid,
			first_shown = nullif(@first_shown, '')::date, stage = @stage, stage_at = nullif(@stage_at, '')::timestamptz,
			date_applied = nullif(@date_applied, '')::date, note = @note
		WHERE id = @id`, args)
	return err
}

var ErrNotFound = errors.New("this application does not exist")

func (log *Log) Find(id string) (*Application, error) {
	for _, app := range log.Applications {
		if app.ID == id {
			return app, nil
		}
	}
	return nil, ErrNotFound
}
