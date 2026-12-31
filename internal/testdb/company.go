package testdb

import (
	"context"
	"fmt"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/domain/company"
)

// ID is for tests that need to know an id beforehand.
func ID(number int) string { return fmt.Sprintf("00000000-0000-7000-8000-%012d", number) }

// AddCompany stores the company of a board. Without an id it gets one, which is in the answer.
func AddCompany(t *testing.T, pool *pgxpool.Pool, b company.Board) company.Board {
	t.Helper()
	err := pool.QueryRow(context.Background(), `
		INSERT INTO companies (id, name, kvk, board, slug)
		VALUES (coalesce(nullif($1, '')::uuid, uuidv7()), $2, $3, $4, $5) RETURNING id`,
		b.Sponsor.ID, b.Sponsor.Name, b.Sponsor.KvK, b.Kind, b.Slug).Scan(&b.Sponsor.ID)
	if err != nil {
		t.Fatal(err)
	}
	return b
}
