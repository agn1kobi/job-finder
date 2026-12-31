package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

// companyNamed only picks a company when exactly one has this name. Otherwise the
// application gets a company outside the register, because a guess could be wrong.
func companyNamed(ctx context.Context, tx pgx.Tx, name string) (id string, err error) {
	// You can have said before which company this is.
	err = tx.QueryRow(ctx, `
		SELECT any_value(company_id) FROM applications WHERE lower(company) = lower($1)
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
