package repository

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/domain/company"
)

type Companies struct {
	pool *pgxpool.Pool
}

func NewCompanies(pool *pgxpool.Pool) *Companies { return &Companies{pool: pool} }

func (s *Companies) Find(ctx context.Context, id string) (c company.Company, err error) {
	var key pgtype.UUID
	if key.Scan(id) != nil {
		return c, company.ErrNotFound
	}
	c, err = scanCompany(s.pool.QueryRow(ctx, selectCompanies+" WHERE id = $1", key))
	if errors.Is(err, pgx.ErrNoRows) {
		return c, company.ErrNotFound
	}
	return c, err
}

func (s *Companies) SaveLookedAt(ctx context.Context, id string, at *time.Time) error {
	done, err := s.pool.Exec(ctx, "UPDATE companies SET looked_at = $2 WHERE id::text = $1", id, at)
	if err == nil && done.RowsAffected() == 0 {
		return company.ErrNotFound
	}
	return err
}

const selectCompanies = `
	SELECT id, name, ARRAY(SELECT name FROM company_names WHERE company_id = companies.id ORDER BY name), kvk, board, slug, on_register, website, proof, note, looked_at, checked_on IS NOT NULL,
		read_at, coalesce(last_jobs, 0), coalesce(problem, ''), coalesce(failures, 0), failing_since, empty_since
	FROM companies LEFT JOIN boards ON company_id = id`

func scanCompany(row pgx.Row) (c company.Company, err error) {
	var read company.Read
	var at *time.Time
	err = row.Scan(
		&c.Sponsor.ID, &c.Sponsor.Name, &c.OtherNames, &c.Sponsor.KvK, &c.Kind, &c.Slug, &c.OnRegister, &c.Website, &c.Proof, &c.Note, &c.LookedAt, &c.WasSearched,
		&at, &read.Jobs, &read.Problem, &read.Failures, &read.FailingSince, &read.EmptySince)
	if at != nil {
		read.At = *at
		c.Read = &read
	}
	return c, err
}
