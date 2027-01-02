package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/database"
)

type Jobs struct {
	pool *pgxpool.Pool
}

func NewJobs(pool *pgxpool.Pool) *Jobs {
	return &Jobs{pool: pool}
}

// Save leaves the jobs of other companies alone, unless they have no jobs page anymore.
func (s *Jobs) Save(ctx context.Context, results []company.Fetched) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// "Find new jobs" and "Refresh jobs" can save the same company at once.
		if _, err := tx.Exec(ctx, "LOCK TABLE boards IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		if err := addJobs(ctx, tx, results); err != nil {
			return err
		}
		if err := saveBoards(ctx, tx, results); err != nil {
			return err
		}
		return closeJobs(ctx, tx, results)
	})
}

func closeJobs(ctx context.Context, tx pgx.Tx, results []company.Fetched) error {
	unsure, read := []string{}, []string{}
	for _, result := range results {
		read = append(read, result.Board.Sponsor.ID)
		if result.MayMissJobs() {
			unsure = append(unsure, result.Board.Sponsor.ID)
		}
	}
	// now() is the start of this transaction, so what addJobs just saw has exactly that time.
	_, err := tx.Exec(ctx, `
		UPDATE jobs SET open = false
		WHERE open AND last_seen < now() AND (last_seen < now() - $2::interval OR company_id <> ALL($1::uuid[]))
			AND (company_id = ANY($3::uuid[]) OR company_id IN (SELECT id FROM companies WHERE board = ''))`, unsure, company.KeepUnseen, read)
	return err
}

func addJobs(ctx context.Context, tx pgx.Tx, results []company.Fetched) error {
	_, err := tx.Exec(ctx, `CREATE TEMP TABLE fetched
		(company_id uuid, role text, url text, location text, posted_on date) ON COMMIT DROP`)
	if err != nil {
		return err
	}
	var rows [][]any
	for _, result := range results {
		for _, job := range result.Jobs {
			rows = append(rows, []any{result.Board.Sponsor.ID, database.CleanText(job.Role),
				database.CleanText(job.URL), database.CleanText(job.Location), dateOrNull(job.PostedOn)})
		}
	}
	columns := []string{"company_id", "role", "url", "location", "posted_on"}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"fetched"}, columns, pgx.CopyFromRows(rows)); err != nil {
		return err
	}
	// GROUP BY, because some boards list the same job twice.
	_, err = tx.Exec(ctx, `
		INSERT INTO jobs (company_id, role, url, location, posted_on)
		SELECT company_id, role, url, location, max(posted_on) FROM fetched
		GROUP BY company_id, role, url, location
		ON CONFLICT (company_id, md5(role || ' ' || url || ' ' || location))
			DO UPDATE SET last_seen = now(), open = true, posted_on = coalesce(EXCLUDED.posted_on, jobs.posted_on)`)
	return err
}

func (s *Jobs) DetailsToRead(ctx context.Context, companyIDs []string) ([]vacancy.Job, error) {
	return s.read(ctx, openJobs+" AND posted_on IS NULL AND date_read_at IS NULL AND url <> '' AND company_id = ANY($1::uuid[]) ORDER BY jobs.id", companyIDs)
}

func (s *Jobs) SaveDetails(ctx context.Context, read []vacancy.Job) error {
	batch := &pgx.Batch{}
	for _, job := range read {
		batch.Queue("UPDATE jobs SET posted_on = $2, place = $3, date_read_at = now() WHERE id = $1", job.ID, dateOrNull(job.PostedOn), database.CleanText(job.Location))
	}
	return s.pool.SendBatch(ctx, batch).Close()
}

func dateOrNull(day time.Time) *time.Time {
	if day.IsZero() {
		return nil
	}
	return &day
}

const openJobs = `
	SELECT jobs.id, company_id, name, kvk, role, url, coalesce(nullif(location, ''), place), posted_on, first_seen
	FROM jobs JOIN companies ON companies.id = company_id
	WHERE open`

func (s *Jobs) Open(ctx context.Context) ([]vacancy.Job, error) {
	return s.read(ctx, openJobs+" ORDER BY jobs.id")
}

func (s *Jobs) Count(ctx context.Context) (counts health.Result, err error) {
	err = s.pool.QueryRow(ctx, `SELECT (SELECT count(*) FROM jobs WHERE open), (SELECT count(*) FROM boards WHERE problem <> '')`).Scan(
		&counts.Found, &counts.Failed)
	return counts, err
}

func (s *Jobs) OpenAt(ctx context.Context, companyIDs ...string) ([]vacancy.Job, error) {
	return s.read(ctx, openJobs+" AND company_id = ANY($1::uuid[]) ORDER BY posted_on DESC NULLS LAST, role", companyIDs)
}

func (s *Jobs) read(ctx context.Context, sql string, values ...any) ([]vacancy.Job, error) {
	rows, err := s.pool.Query(ctx, sql, values...)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (job vacancy.Job, err error) {
		var posted *time.Time
		err = row.Scan(&job.ID, &job.CompanyID, &job.Company, &job.KvK, &job.Role, &job.URL, &job.Location, &posted, &job.FirstSeen)
		if posted != nil {
			job.PostedOn = *posted
		}
		return job, err
	})
}
