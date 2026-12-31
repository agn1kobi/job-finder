// Package inbox keeps a copy of your email in the database.
package inbox

import (
	"context"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/mail"
)

// Store reads and writes the emails table.
type Store struct {
	pool *pgxpool.Pool
}

// NewStore returns the emails in a database.
func NewStore(pool *pgxpool.Pool) *Store {
	return &Store{pool: pool}
}

// missing returns the ids that are not stored yet, in the same order.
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

// save stores all messages or none. One that is stored already stays as it is.
func (s *Store) save(ctx context.Context, messages []mail.Message) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		batch := &pgx.Batch{}
		for _, m := range messages {
			batch.Queue(`
				INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8) ON CONFLICT DO NOTHING`,
				m.ID, m.ThreadID, m.Email.Date, clean(m.Email.FromName), clean(m.Email.FromAddress),
				clean(m.Email.Subject), clean(m.Email.Body), m.Raw)
		}
		return tx.SendBatch(ctx, batch).Close()
	})
}

// clean drops what Postgres refuses in a text: zero bytes, and letters in an
// old encoding. The raw column still has the original.
func clean(text string) string {
	return strings.ToValidUTF8(strings.ReplaceAll(text, "\x00", ""), "\uFFFD")
}

// AboutApplications returns the emails since a day that could be about an
// application, oldest first. The mail package decides what they mean.
func (s *Store) AboutApplications(ctx context.Context, since time.Time) ([]mail.Email, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT from_name, from_address, subject, body, sent_at AS date FROM emails
		WHERE sent_at >= $1
			AND from_address <> 'jobalerts-noreply@linkedin.com'
			AND subject || ' ' || body ~* '\m(application|applying|applied|interview|kandidaten)\M|sollicit'
		ORDER BY sent_at`, since)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[mail.Email])
}
