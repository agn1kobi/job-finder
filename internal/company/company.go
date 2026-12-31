// Package company knows the companies: those on the sponsor register, and others you applied to.
package company

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/board"
)

type Company struct {
	board.Board
	OnRegister bool
	Website    string
	Proof      string
	Note       string
	Read       *Read // nil when it has no jobs page, or one that was never read
}

func (c Company) HasPage() bool { return c.Kind != "" }

func (c Company) WebsiteIsGuess() bool { return c.Proof == "name" }

// Read is what happened the last time that its jobs page was read.
type Read struct {
	At      time.Time
	Jobs    int // the last time that it had any
	Problem string
	Since   *time.Time // when it became empty or started to fail
}

var ErrNotFound = errors.New("this company does not exist")

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store { return &Store{pool: pool} }

func (s *Store) Find(ctx context.Context, id string) (c Company, err error) {
	var key pgtype.UUID
	if key.Scan(id) != nil {
		return c, ErrNotFound
	}
	var read Read
	var at *time.Time
	err = s.pool.QueryRow(ctx, `
		SELECT id, name, kvk, board, slug, on_register, website, proof, note,
			read_at, coalesce(last_jobs, 0), coalesce(problem, ''), coalesce(failing_since, empty_since)
		FROM companies LEFT JOIN boards ON company_id = id WHERE id = $1`, key).Scan(
		&c.Sponsor.ID, &c.Sponsor.Name, &c.Sponsor.KvK, &c.Kind, &c.Slug, &c.OnRegister, &c.Website, &c.Proof, &c.Note,
		&at, &read.Jobs, &read.Problem, &read.Since)
	if errors.Is(err, pgx.ErrNoRows) {
		return c, ErrNotFound
	}
	if at != nil {
		read.At = *at
		c.Read = &read
	}
	return c, err
}
