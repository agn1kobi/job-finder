package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/infrastructure/database"
)

const tooManyFailures = 3

func saveBoards(ctx context.Context, tx pgx.Tx, results []company.Fetched) error {
	batch := &pgx.Batch{}
	for _, result := range results {
		company := result.Board.Sponsor.ID
		if result.Err != nil {
			batch.Queue(`
				INSERT INTO boards (company_id, last_jobs, failures, failing_since, problem)
				VALUES ($1, 0, 1, now(), $2)
				ON CONFLICT (company_id) DO UPDATE SET problem = $2, read_at = now(),
					failures = boards.failures + 1, failing_since = coalesce(boards.failing_since, now())`,
				company, database.CleanText(result.Err.Error()))
			continue
		}
		batch.Queue(`
			INSERT INTO boards (company_id, last_jobs) VALUES ($1, $2)
			ON CONFLICT (company_id) DO UPDATE SET problem = '', read_at = now(),
				failures = 0, failing_since = NULL,
				last_jobs = CASE WHEN $2 > 0 THEN $2 ELSE boards.last_jobs END,
				empty_since = CASE WHEN $2 > 0 THEN NULL ELSE coalesce(boards.empty_since, now()) END`,
			company, len(result.Jobs))
	}
	// now() is the same in the whole transaction, so this keeps all of the above.
	batch.Queue("DELETE FROM boards WHERE read_at < now()")
	return tx.SendBatch(ctx, batch).Close()
}
