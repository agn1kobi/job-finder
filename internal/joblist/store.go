// Package joblist keeps the jobs of all boards in the database, so that showing
// them does not need a download.
package joblist

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/database"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

// Store keeps the jobs in the database.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore returns the jobs in a database.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// Save stores what FetchAll read, from all boards at once. New jobs are added,
// and jobs that are no longer on their board are closed. When a board could
// not be read we know nothing new, so its jobs stay open. Only after a week
// without them do we give up.
func (s *Store) Save(ctx context.Context, results []board.Result) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if err := addJobs(ctx, tx, results); err != nil {
			return err
		}
		if err := saveBoards(ctx, tx, results); err != nil {
			return err
		}
		var names, numbers []string // of the companies whose board failed
		for _, result := range results {
			if result.Err != nil {
				names = append(names, database.CleanText(result.Board.Sponsor.Name))
				numbers = append(numbers, result.Board.Sponsor.KvK)
			}
		}
		// now() is the start of this transaction, so what addJobs just saw has
		// exactly that time.
		_, err := tx.Exec(ctx, `
			UPDATE jobs SET open = false
			WHERE open AND last_seen < now() AND (
				last_seen < now() - interval '7 days'
				OR (company, kvk) NOT IN (SELECT * FROM unnest($1::text[], $2::text[])))`, names, numbers)
		return err
	})
}

// addJobs first copies all jobs to a temporary table, because adding thousands
// one by one is slow.
func addJobs(ctx context.Context, tx pgx.Tx, results []board.Result) error {
	_, err := tx.Exec(ctx, `CREATE TEMP TABLE fetched
		(company text, kvk text, role text, url text, location text, posted_on date) ON COMMIT DROP`)
	if err != nil {
		return err
	}
	var rows [][]any
	for _, result := range results {
		for _, job := range result.Jobs {
			rows = append(rows, []any{database.CleanText(job.Company), job.KvK, database.CleanText(job.Role),
				database.CleanText(job.URL), database.CleanText(job.Location), dateOrNull(job.PostedOn)})
		}
	}
	columns := []string{"company", "kvk", "role", "url", "location", "posted_on"}
	if _, err := tx.CopyFrom(ctx, pgx.Identifier{"fetched"}, columns, pgx.CopyFromRows(rows)); err != nil {
		return err
	}
	// GROUP BY, because some boards list the same job twice.
	_, err = tx.Exec(ctx, `
		INSERT INTO jobs (company, kvk, role, url, location, posted_on)
		SELECT company, kvk, role, url, location, max(posted_on) FROM fetched
		GROUP BY company, kvk, role, url, location
		ON CONFLICT (company, kvk, md5(role || ' ' || url || ' ' || location))
			DO UPDATE SET last_seen = now(), open = true, posted_on = EXCLUDED.posted_on`)
	return err
}

func dateOrNull(day time.Time) *time.Time {
	if day.IsZero() {
		return nil
	}
	return &day
}

// Open returns the jobs that are still on their board.
func (s *Store) Open(ctx context.Context) ([]vacancy.Job, error) {
	rows, err := s.pool.Query(ctx, "SELECT company, kvk, role, url, location, posted_on FROM jobs WHERE open ORDER BY id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (job vacancy.Job, err error) {
		var posted *time.Time
		err = row.Scan(&job.Company, &job.KvK, &job.Role, &job.URL, &job.Location, &posted)
		if posted != nil {
			job.PostedOn = *posted
		}
		return job, err
	})
}
