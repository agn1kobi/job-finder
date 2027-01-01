package repository

import (
	"context"
	"fmt"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/domain/application"
)

type Applications struct {
	pool *pgxpool.Pool
}

func NewApplications(pool *pgxpool.Pool) *Applications {
	return &Applications{pool: pool}
}

func (s *Applications) Load(ctx context.Context) (*application.Log, error) {
	return load(ctx, s.pool)
}

func (s *Applications) Update(ctx context.Context, change func(*application.Log) error) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error { return update(ctx, tx, change) })
}

func update(ctx context.Context, tx pgx.Tx, change func(*application.Log) error) error {
	if _, err := tx.Exec(ctx, "LOCK TABLE applications IN SHARE ROW EXCLUSIVE MODE"); err != nil {
		return err
	}
	log, err := load(ctx, tx)
	if err != nil {
		return err
	}
	before := map[string]application.Application{}
	for _, app := range log.Applications {
		before[app.ID] = *app
	}
	if err := change(log); err != nil {
		return err
	}
	return saveChanged(ctx, tx, log, before)
}

func saveChanged(ctx context.Context, tx pgx.Tx, log *application.Log, before map[string]application.Application) error {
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

func load(ctx context.Context, db querier) (*application.Log, error) {
	rows, err := db.Query(ctx, `
		SELECT applications.id, companies.name AS company, applications.role, applications.company_id::text AS company_id, coalesce(job_id::text, '') AS job_id,
			coalesce(url, '') AS link, coalesce(to_char(posted_on, 'YYYY-MM-DD'), '') AS posted_on, coalesce(to_char(first_shown, 'YYYY-MM-DD'), '') AS first_shown,
			stage, coalesce(to_char(stage_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), '') AS stage_at,
			coalesce(to_char(date_applied, 'YYYY-MM-DD'), '') AS date_applied,
			coalesce(to_char(applied_at AT TIME ZONE 'UTC', 'YYYY-MM-DD"T"HH24:MI:SS"Z"'), '') AS applied_at, applications.note,
			coalesce(original_id::text, '') AS original_id
		FROM applications JOIN companies ON companies.id = applications.company_id LEFT JOIN jobs ON jobs.id = job_id ORDER BY applications.id`)
	if err != nil {
		return nil, err
	}
	apps, err := pgx.CollectRows(rows, pgx.RowToAddrOfStructByName[application.Application])
	if err != nil {
		return nil, err
	}
	names, err := otherNames(ctx, db)
	return &application.Log{Applications: apps, OtherNames: names}, err
}

func save(ctx context.Context, tx pgx.Tx, app *application.Application) (err error) {
	if app.CompanyID == "" {
		if app.CompanyID, err = companyNamed(ctx, tx, app.Company); err != nil {
			return err
		}
		if err = addName(ctx, tx, app.CompanyID, app.Company); err != nil {
			return err
		}
	}
	args := pgx.NamedArgs{
		"id": app.ID, "role": app.Role, "company_id": app.CompanyID, "job_id": app.JobID, "first_shown": app.FirstShown,
		"stage": app.Stage, "stage_at": app.StageAt, "date_applied": app.DateApplied, "applied_at": app.AppliedAt,
		"note": app.Note, "original_id": app.OriginalID,
	}
	if app.ID == "" {
		return tx.QueryRow(ctx, `
			INSERT INTO applications (role, company_id, job_id, first_shown, stage, stage_at, date_applied, applied_at, note, original_id)
			VALUES (@role, @company_id, nullif(@job_id, '')::uuid, nullif(@first_shown, '')::date, @stage,
				nullif(@stage_at, '')::timestamptz, nullif(@date_applied, '')::date, nullif(@applied_at, '')::timestamptz, @note, nullif(@original_id, '')::uuid)
			RETURNING id`, args).Scan(&app.ID)
	}
	_, err = tx.Exec(ctx, `
		UPDATE applications SET role = @role, company_id = @company_id, job_id = nullif(@job_id, '')::uuid,
			first_shown = nullif(@first_shown, '')::date, stage = @stage, stage_at = nullif(@stage_at, '')::timestamptz,
			date_applied = nullif(@date_applied, '')::date, applied_at = nullif(@applied_at, '')::timestamptz, note = @note,
			original_id = nullif(@original_id, '')::uuid
		WHERE id = @id`, args)
	return err
}
