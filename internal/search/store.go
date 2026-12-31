package search

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

// Store keeps the companies in the database.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore returns the companies in a database.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// SaveRegister adds new companies and marks those that left the register. What
// the search learned about a company stays.
func (s *Store) SaveRegister(ctx context.Context, sponsors []vacancy.Sponsor) error {
	names, numbers := make([]string, len(sponsors)), make([]string, len(sponsors))
	for i, sponsor := range sponsors {
		names[i], numbers[i] = sponsor.Name, sponsor.KvK
	}
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "UPDATE companies SET on_register = false"); err != nil {
			return err
		}
		// GROUP BY, because the register has some companies twice.
		_, err := tx.Exec(ctx, `
			INSERT INTO companies (name, kvk)
			SELECT name, kvk FROM unnest($1::text[], $2::text[]) WITH ORDINALITY AS register (name, kvk, position)
			GROUP BY name, kvk ORDER BY min(position)
			ON CONFLICT (name, kvk) DO UPDATE SET on_register = true`, names, numbers)
		return err
	})
}

// unchecked returns the companies on the register that were not searched yet.
func (s *Store) unchecked(ctx context.Context) ([]vacancy.Sponsor, error) {
	rows, err := s.pool.Query(ctx, "SELECT name, kvk FROM companies WHERE on_register AND checked_on IS NULL ORDER BY id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[vacancy.Sponsor])
}

// saveFound stores what the search learned today.
func (s *Store) saveFound(ctx context.Context, found []Found) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, f := range found {
			batch.Queue(`
				UPDATE companies SET board = $3, slug = $4, website = $5, proof = $6, checked_on = current_date
				WHERE name = $1 AND kvk = $2`,
				f.Sponsor.Name, f.Sponsor.KvK, f.Kind, f.Slug, f.Website, f.Proof)
		}
		return tx.SendBatch(ctx, batch).Close()
	})
}

// progress is how far the search is.
type progress struct {
	Checked, Websites, Boards int
}

func (s *Store) progress(ctx context.Context) (p progress, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE website <> ''), count(*) FILTER (WHERE board <> '')
		FROM companies WHERE checked_on IS NOT NULL`).Scan(&p.Checked, &p.Websites, &p.Boards)
	return p, err
}

// Boards returns the boards that the search found.
func (s *Store) Boards(ctx context.Context) ([]board.Board, error) {
	rows, err := s.pool.Query(ctx, "SELECT name, kvk, board, slug FROM companies WHERE board <> '' ORDER BY id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (b board.Board, err error) {
		err = row.Scan(&b.Sponsor.Name, &b.Sponsor.KvK, &b.Kind, &b.Slug)
		return b, err
	})
}

// GuessedWebsites returns, by KvK number, the websites that only fit the name
// of the company. They can belong to another company with that name.
func (s *Store) GuessedWebsites(ctx context.Context) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, "SELECT kvk, website FROM companies WHERE proof = 'name' AND kvk <> ''")
	if err != nil {
		return nil, err
	}
	guessed := map[string]string{}
	var kvk, website string
	_, err = pgx.ForEachRow(rows, []any{&kvk, &website}, func() error {
		guessed[kvk] = website
		return nil
	})
	return guessed, err
}
