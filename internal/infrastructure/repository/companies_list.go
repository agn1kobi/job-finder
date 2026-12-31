package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/domain/company"
)

const (
	isNamed = `($1 = '' OR strpos(lower(name), lower($1)) > 0
		OR id IN (SELECT company_id FROM company_names WHERE strpos(lower(company_names.name), lower($1)) > 0))`
	isMine   = "(note <> '' OR id IN (SELECT company_id FROM applications))"
	isBroken = "coalesce(failures >= $2 OR (failures = 0 AND empty_since IS NOT NULL AND last_jobs > 0), false)"
)

func (s *Companies) Count(ctx context.Context, search string) (counts company.Counts, err error) {
	err = s.pool.QueryRow(ctx, `
		SELECT count(*), count(*) FILTER (WHERE `+isMine+`), count(*) FILTER (WHERE `+isBroken+`)
		FROM companies LEFT JOIN boards ON company_id = id WHERE `+isNamed, search, tooManyFailures).Scan(
		&counts.All, &counts.Mine, &counts.Broken)
	return counts, err
}

func (s *Companies) List(ctx context.Context, group company.Group, search string, from, limit int) ([]company.Company, error) {
	rows, err := s.pool.Query(ctx, selectCompanies+`
		WHERE `+isNamed+` AND ($3 = 'all' OR ($3 = 'mine' AND `+isMine+`) OR ($3 = 'broken' AND `+isBroken+`))
		ORDER BY CASE WHEN $3 = 'broken' THEN last_jobs END DESC NULLS LAST, `+isMine+` DESC, lower(name), id OFFSET $4 LIMIT $5`, search, tooManyFailures, string(group), from, limit)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (company.Company, error) { return scanCompany(row) })
}
