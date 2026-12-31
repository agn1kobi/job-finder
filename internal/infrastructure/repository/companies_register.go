package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

func (s *Companies) SaveRegister(ctx context.Context, sponsors []vacancy.Sponsor) error {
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

func (s *Companies) Unchecked(ctx context.Context) ([]vacancy.Sponsor, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, name, kvk FROM companies WHERE on_register AND checked_on IS NULL ORDER BY id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[vacancy.Sponsor])
}

func (s *Companies) SaveFound(ctx context.Context, found []company.Found) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, f := range found {
			batch.Queue(`
				UPDATE companies SET board = $2, slug = $3, website = $4, proof = $5, checked_on = current_date
				WHERE id = $1`,
				f.Sponsor.ID, f.Kind, f.Slug, f.Website, f.Proof)
		}
		return tx.SendBatch(ctx, batch).Close()
	})
}

func (s *Companies) Notes(ctx context.Context) ([]company.Note, error) {
	rows, err := s.pool.Query(ctx, "SELECT name, note FROM companies WHERE note <> '' ORDER BY lower(name)")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByPos[company.Note])
}

type Progress struct {
	Checked, Websites, Boards int
}

func (s *Companies) Progress(ctx context.Context) (p Progress, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE website <> ''), count(*) FILTER (WHERE board <> '')
		FROM companies WHERE checked_on IS NOT NULL`).Scan(&p.Checked, &p.Websites, &p.Boards)
	return p, err
}

func (s *Companies) Boards(ctx context.Context) ([]company.Board, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, name, kvk, board, slug FROM companies WHERE board <> '' ORDER BY id")
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (b company.Board, err error) {
		err = row.Scan(&b.Sponsor.ID, &b.Sponsor.Name, &b.Sponsor.KvK, &b.Kind, &b.Slug)
		return b, err
	})
}

func (s *Companies) GuessedWebsites(ctx context.Context) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, website FROM companies
		WHERE proof = 'name' AND id IN (SELECT company_id FROM applications WHERE stage = 'to apply')`)
	if err != nil {
		return nil, err
	}
	guessed := map[string]string{}
	var id string
	var website string
	_, err = pgx.ForEachRow(rows, []any{&id, &website}, func() error {
		guessed[id] = website
		return nil
	})
	return guessed, err
}
