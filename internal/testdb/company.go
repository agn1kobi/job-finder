package testdb

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/board"
)

// AddCompany stores the company of a board, and returns the board with the id that it got.
func AddCompany(t *testing.T, pool *pgxpool.Pool, b board.Board) board.Board {
	t.Helper()
	err := pool.QueryRow(context.Background(), "INSERT INTO companies (name, kvk, board, slug) VALUES ($1, $2, $3, $4) RETURNING id",
		b.Sponsor.Name, b.Sponsor.KvK, b.Kind, b.Slug).Scan(&b.Sponsor.ID)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
