package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/domain/letter"
	"github.com/agn1kobi/job-finder/internal/infrastructure/database"
)

type Letters struct{ pool *pgxpool.Pool }

func NewLetters(pool *pgxpool.Pool) *Letters { return &Letters{pool} }

func (s *Letters) Find(ctx context.Context, applicationID string) (found letter.Letter, err error) {
	err = s.pool.QueryRow(ctx, "SELECT job, letter FROM letters WHERE application_id = $1", applicationID).Scan(&found.Job, &found.Text)
	if errors.Is(err, pgx.ErrNoRows) {
		return letter.Letter{}, nil
	}
	return found, err
}

func (s *Letters) Save(ctx context.Context, applicationID string, changed letter.Letter) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO letters (application_id, job, letter) VALUES ($1, $2, $3)
		ON CONFLICT (application_id) DO UPDATE SET job = EXCLUDED.job, letter = EXCLUDED.letter`,
		applicationID, database.CleanText(changed.Job), database.CleanText(changed.Text))
	return err
}
