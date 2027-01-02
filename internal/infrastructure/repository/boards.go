package repository

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/infrastructure/database"
)

func saveBoards(ctx context.Context, tx pgx.Tx, results []company.Fetched) error {
	before, err := readBoards(ctx, tx)
	if err != nil {
		return err
	}
	now := time.Now()
	batch := &pgx.Batch{}
	for _, result := range results {
		id := result.Board.Sponsor.ID
		read := before[id].Next(result, now)
		batch.Queue(`
			INSERT INTO boards (company_id, read_at, last_jobs, problem, failures, failing_since, empty_since, broken, refused)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (company_id) DO UPDATE SET read_at = excluded.read_at, last_jobs = excluded.last_jobs, problem = excluded.problem,
				failures = excluded.failures, failing_since = excluded.failing_since, empty_since = excluded.empty_since, broken = excluded.broken, refused = excluded.refused`,
			id, read.At, read.Jobs, database.CleanText(read.Problem), read.Failures, read.FailingSince, read.EmptySince, read.IsBroken(), read.IsRefused())
	}
	batch.Queue("DELETE FROM boards USING companies WHERE company_id = id AND board = ''")
	return tx.SendBatch(ctx, batch).Close()
}

func readBoards(ctx context.Context, tx pgx.Tx) (map[string]company.Read, error) {
	rows, err := tx.Query(ctx, "SELECT company_id, read_at, last_jobs, problem, failures, failing_since, empty_since FROM boards")
	if err != nil {
		return nil, err
	}
	boards := map[string]company.Read{}
	var id string
	var read company.Read
	_, err = pgx.ForEachRow(rows, []any{&id, &read.At, &read.Jobs, &read.Problem, &read.Failures, &read.FailingSince, &read.EmptySince}, func() error {
		boards[id] = read
		return nil
	})
	return boards, err
}
