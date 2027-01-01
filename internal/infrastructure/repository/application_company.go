package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/domain/company"
)

// companyNamed adds a company outside the register when it is not clear which one has this name.
func companyNamed(ctx context.Context, tx pgx.Tx, name string) (id string, err error) {
	companies, err := namedCompanies(ctx, tx)
	if err != nil {
		return "", err
	}
	if id, found := company.Called(name, companies); found {
		return id, nil
	}
	err = tx.QueryRow(ctx, `
		INSERT INTO companies (name, kvk, on_register) VALUES ($1, '', false)
		ON CONFLICT (name, kvk) DO UPDATE SET name = excluded.name RETURNING id`, name).Scan(&id)
	return id, err
}

func namedCompanies(ctx context.Context, tx pgx.Tx) ([]company.Named, error) {
	rows, err := tx.Query(ctx, `
		SELECT id, name, ARRAY(SELECT name FROM company_names WHERE company_id = companies.id) AS other_names,
			EXISTS (SELECT 1 FROM applications WHERE company_id = companies.id) AS applied
		FROM companies`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[company.Named])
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
