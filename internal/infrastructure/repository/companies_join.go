package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

// Similar are the companies on the register that could be the same one under a longer name.
func (s *Companies) Similar(ctx context.Context, name string) ([]vacancy.Sponsor, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, name, kvk FROM companies WHERE on_register ORDER BY name")
	if err != nil {
		return nil, err
	}
	all, err := pgx.CollectRows(rows, pgx.RowToStructByPos[vacancy.Sponsor])
	var similar []vacancy.Sponsor
	for _, sponsor := range all {
		if vacancy.SameCompany(sponsor.Name, name) {
			similar = append(similar, sponsor)
		}
	}
	return similar, err
}

// Join moves everything of one company to another, and removes it. Its names move too, so
// the next application or email with such a name goes to the right company.
func (s *Companies) Join(ctx context.Context, id, into string) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "LOCK TABLE applications IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		done, err := tx.Exec(ctx, `
			UPDATE companies AS kept SET note = concat_ws('; ', nullif(kept.note, ''), nullif(gone.note, ''))
			FROM companies AS gone
			WHERE kept.id::text = $2 AND kept.on_register AND gone.id::text = $1 AND NOT gone.on_register
				AND NOT EXISTS (SELECT 1 FROM jobs WHERE company_id = gone.id)
				AND NOT EXISTS (SELECT 1 FROM boards WHERE company_id = gone.id)`, id, into)
		if err != nil {
			return err
		}
		if done.RowsAffected() == 0 {
			return company.ErrCannotJoin
		}
		if _, err := tx.Exec(ctx, "UPDATE applications SET company_id = $2 WHERE company_id = $1", id, into); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO company_names (company_id, name)
			SELECT kept.id, old.name
			FROM (SELECT name FROM companies WHERE id = $1 UNION SELECT name FROM company_names WHERE company_id = $1) AS old
			JOIN companies AS kept ON kept.id = $2 AND lower(kept.name) <> lower(old.name)
			ON CONFLICT DO NOTHING`, id, into)
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "DELETE FROM companies WHERE id = $1", id)
		return err
	})
}
