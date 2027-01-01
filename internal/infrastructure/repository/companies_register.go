package repository

import (
	"context"
	"time"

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
		if _, err := tx.Exec(ctx, renameCompanies, names, numbers); err != nil {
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

// A company with a new name on the register keeps its row, and with it its jobs and applications.
// Some government bodies share a KvK number, so this is only for a number with one company.
const renameCompanies = `
	WITH renamed AS (
		SELECT any_value(companies.id) AS id, any_value(companies.name) AS old, any_value(register.name) AS new
		FROM companies JOIN (SELECT DISTINCT * FROM unnest($1::text[], $2::text[]) AS entry (name, kvk)) AS register USING (kvk)
		WHERE kvk <> '' GROUP BY kvk
		HAVING count(*) = 1 AND any_value(companies.name) <> any_value(register.name)
	), remembered AS (
		INSERT INTO company_names (company_id, name) SELECT id, old FROM renamed WHERE lower(old) <> lower(new)
		ON CONFLICT DO NOTHING
	), no_longer_other AS (
		DELETE FROM company_names USING renamed WHERE company_id = renamed.id AND lower(name) = lower(new)
	)
	UPDATE companies SET name = new FROM renamed WHERE companies.id = renamed.id`

// Searched gives every company on the register.
func (s *Companies) Searched(ctx context.Context) ([]company.Searched, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, kvk, board, slug, website, proof, checked_on, EXISTS (SELECT 1 FROM jobs WHERE company_id = companies.id)
		FROM companies WHERE on_register ORDER BY id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (c company.Searched, err error) {
		err = row.Scan(&c.Sponsor.ID, &c.Sponsor.Name, &c.Sponsor.KvK, &c.Kind, &c.Slug, &c.Website, &c.Proof, &c.On, &c.HadJobs)
		return c, err
	})
}

func (s *Companies) SaveFound(ctx context.Context, found []company.Found) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, f := range found {
			// What is known about reading the old page says nothing about the new one.
			batch.Queue("DELETE FROM boards USING companies WHERE company_id = id AND id = $1 AND (board, slug) <> ($2, $3)", f.Sponsor.ID, f.Kind, f.Slug)
			// The jobs of the old page can be of another company. Those on the new page open again when it is read.
			batch.Queue(`
				UPDATE jobs SET open = false FROM companies
				WHERE company_id = companies.id AND companies.id = $1 AND open AND (board, slug) <> ($2, $3)`, f.Sponsor.ID, f.Kind, f.Slug)
			batch.Queue(`
				UPDATE companies SET board = $2, slug = $3, website = $4, proof = $5, checked_on = current_date
				WHERE id = $1`,
				f.Sponsor.ID, f.Kind, f.Slug, f.Website, f.Proof)
		}
		return tx.SendBatch(ctx, batch).Close()
	})
}

func (s *Companies) BoardsReadBefore(ctx context.Context, moment time.Time) ([]company.Board, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, name, kvk, board, slug FROM companies LEFT JOIN boards ON company_id = id
		WHERE board <> '' AND (read_at IS NULL OR read_at < $1) ORDER BY id`, moment)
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
