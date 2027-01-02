package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/domain/company"
)

const (
	isNamed = `($1 = '' OR strpos(lower(name), lower($1)) > 0
		OR id IN (SELECT company_id FROM company_names WHERE strpos(lower(company_names.name), lower($1)) > 0))`
	isMine    = "(note <> '' OR id IN (SELECT company_id FROM applications))"
	isBroken  = "coalesce(broken, false)"
	isRefused = "coalesce(refused, false)"
)

func (s *Companies) Count(ctx context.Context, search string) (counts company.Counts, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE `+isMine+`), count(*) FILTER (WHERE `+isBroken+`), count(*) FILTER (WHERE `+isRefused+`)
		FROM companies LEFT JOIN boards ON company_id = id WHERE `+isNamed, search).Scan(
		&counts.All, &counts.Mine, &counts.Broken, &counts.Refused)
	return counts, err
}

func (s *Companies) List(ctx context.Context, group company.Group, search string, from, limit int) ([]company.Company, error) {
	rows, err := s.pool.Query(ctx, selectCompanies+`
		WHERE `+isNamed+` AND ($2 = 'all' OR ($2 = 'mine' AND `+isMine+`) OR ($2 = 'broken' AND `+isBroken+`) OR ($2 = 'refused' AND `+isRefused+`))
		ORDER BY ($2 IN ('all', 'refused') AND `+isRefused+` AND looked_at IS NULL) DESC, CASE WHEN $2 = 'broken' THEN last_jobs END DESC NULLS LAST, `+isMine+` DESC, lower(name), id OFFSET $3 LIMIT $4`, search, string(group), from, limit)
	return collectCompanies(rows, err)
}

func (s *Companies) OnRegister(ctx context.Context, search string) ([]company.Company, error) {
	rows, err := s.pool.Query(ctx, selectCompanies+" WHERE on_register AND "+isNamed+" ORDER BY lower(name), id", search)
	return collectCompanies(rows, err)
}

func collectCompanies(rows pgx.Rows, err error) ([]company.Company, error) {
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (company.Company, error) { return scanCompany(row) })
}
