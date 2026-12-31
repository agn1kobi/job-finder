package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// companyNamed only picks a company when exactly one has this name. Otherwise the
// application gets a company outside the register, because a guess could be wrong.
func companyNamed(ctx context.Context, tx pgx.Tx, name string) (id string, err error) {
	// You can have applied there before, also under another name.
	err = tx.QueryRow(ctx, `
		SELECT any_value(company_id) FROM (
			SELECT company_id, name FROM company_names
			UNION SELECT company_id, name FROM applications JOIN companies ON companies.id = company_id
		) WHERE lower(name) = lower($1)
		HAVING count(DISTINCT company_id) = 1`, name).Scan(&id)
	if !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	err = tx.QueryRow(ctx, `
		SELECT any_value(id) FROM companies
		WHERE lower(trim(regexp_replace(name, '\m[bn]\.?v\.?(\s|$)', ' ', 'gi'))) = lower(trim(regexp_replace($1, '\m[bn]\.?v\.?(\s|$)', ' ', 'gi')))
		HAVING count(*) = 1`, name).Scan(&id)
	if !errors.Is(err, pgx.ErrNoRows) {
		return id, err
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO companies (name, kvk, on_register) VALUES ($1, '', false)
		ON CONFLICT (name, kvk) DO UPDATE SET name = excluded.name RETURNING id`, name).Scan(&id)
	return id, err
}

// addName remembers how you or an email called the company, to find it again.
func addName(ctx context.Context, tx pgx.Tx, companyID, name string) error {
	_, err := tx.Exec(ctx, `
		INSERT INTO company_names (company_id, name) SELECT id, $2 FROM companies WHERE id = $1 AND lower(name) <> lower($2)
		ON CONFLICT DO NOTHING`, companyID, name)
	return err
}

func otherNames(ctx context.Context, db querier) (map[string][]string, error) {
	rows, err := db.Query(ctx, "SELECT company_id::text, name FROM company_names ORDER BY name")
	if err != nil {
		return nil, err
	}
	names := map[string][]string{}
	var id, name string
	_, err = pgx.ForEachRow(rows, []any{&id, &name}, func() error {
		names[id] = append(names[id], name)
		return nil
	})
	return names, err
}
