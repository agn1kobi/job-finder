package inbox

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/database"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/infrastructure/gmail"
)

type Store struct {
	pool *pgxpool.Pool
}

func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

func (s *Store) missing(ctx context.Context, ids []string) ([]string, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id FROM unnest($1::text[]) WITH ORDINALITY AS wanted (id, position)
		WHERE NOT EXISTS (SELECT 1 FROM emails WHERE emails.id = wanted.id)
		ORDER BY position`, ids)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowTo[string])
}

func (s *Store) save(ctx context.Context, messages []gmail.Message) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, m := range messages {
			batch.Queue(`
				INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT DO NOTHING`,
				m.Email.ID, m.ThreadID, m.Email.Date, database.CleanText(m.Email.FromName), database.CleanText(m.Email.FromAddress),
				database.CleanText(m.Email.Subject), database.CleanText(m.Email.Body), m.Raw)
		}
		return tx.SendBatch(ctx, batch).Close()
	})
}

func (s *Store) AboutApplications(ctx context.Context) ([]mail.Email, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT id, from_name, from_address, subject, body, sent_at AS date FROM emails
		WHERE from_address <> 'jobalerts-noreply@linkedin.com'
			AND subject || ' ' || body ~* '\m(application|applying|applied|interview|kandidaten)\M|sollicit'
		ORDER BY sent_at`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[mail.Email])
}
