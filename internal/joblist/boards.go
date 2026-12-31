package joblist

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/database"
)

// tooManyFailures is how often in a row a board may fail before we call it
// broken. One failure is usually a website that is down for a moment.
const tooManyFailures = 3

// saveBoards remembers for each board how many jobs it had, or that it failed.
// Boards that we no longer read are forgotten.
func saveBoards(ctx context.Context, tx pgx.Tx, results []board.Result) error {
	batch := &pgx.Batch{}
	for _, result := range results {
		sponsor := result.Board.Sponsor
		company, address := database.CleanText(sponsor.Name), database.CleanText(result.Board.Address())
		if result.Err != nil {
			batch.Queue(`
				INSERT INTO boards (company, kvk, address, last_jobs, failures, failing_since, problem)
				VALUES ($1, $2, $3, 0, 1, now(), $4)
				ON CONFLICT (company, kvk) DO UPDATE SET address = $3, problem = $4, read_at = now(),
					failures = boards.failures + 1, failing_since = coalesce(boards.failing_since, now())`,
				company, sponsor.KvK, address, database.CleanText(result.Err.Error()))
			continue
		}
		batch.Queue(`
			INSERT INTO boards (company, kvk, address, last_jobs) VALUES ($1, $2, $3, $4)
			ON CONFLICT (company, kvk) DO UPDATE SET address = $3, problem = '', read_at = now(),
				failures = 0, failing_since = NULL,
				last_jobs = CASE WHEN $4 > 0 THEN $4 ELSE boards.last_jobs END,
				empty_since = CASE WHEN $4 > 0 THEN NULL ELSE coalesce(boards.empty_since, now()) END`,
			company, sponsor.KvK, address, len(result.Jobs))
	}
	// now() is the same in the whole transaction, so this keeps all of the above.
	batch.Queue("DELETE FROM boards WHERE read_at < now()")
	return tx.SendBatch(ctx, batch).Close()
}

// Broken is a board that seems to have stopped working.
type Broken struct {
	Company string
	Address string
	Before  int    // jobs it had when it still worked
	Problem string // empty when it can be read but has no jobs
	Since   time.Time
}

// BrokenBoards returns the boards that had jobs and now have none, and those
// that keep failing. The ones with the most jobs come first: a company with
// one job may just have filled it.
func (s *Store) BrokenBoards(ctx context.Context) ([]Broken, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT company, address, last_jobs AS before, problem, coalesce(failing_since, empty_since) AS since FROM boards
		WHERE failures >= $1 OR (failures = 0 AND empty_since IS NOT NULL AND last_jobs > 0)
		ORDER BY last_jobs DESC, company`, tooManyFailures)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[Broken])
}
