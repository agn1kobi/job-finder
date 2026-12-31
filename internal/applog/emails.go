package applog

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/database"
	"github.com/agn1kobi/job-finder/internal/mail"
)

// LinkEmails remembers which application each email is about. It replaces all
// older links, so updates must come from all stored emails.
func (s *Store) LinkEmails(ctx context.Context, updates []mail.Update) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		// Two programs that do this at once wait for each other.
		if _, err := tx.Exec(ctx, "LOCK TABLE email_links IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		log, err := load(ctx, tx)
		if err != nil {
			return err
		}
		batch := &pgx.Batch{}
		batch.Queue("DELETE FROM email_links")
		for _, update := range updates {
			var id *int64 // nil is empty in the database
			if app, _ := log.find(update); app != nil {
				id = &app.ID
			}
			batch.Queue("INSERT INTO email_links (email_id, application_id, company, role, result) VALUES ($1, $2, $3, $4, $5)",
				update.Email.ID, id, database.CleanText(update.Company), database.CleanText(update.Role), string(update.Result))
		}
		batch.Queue(linkConversations)
		return tx.SendBatch(ctx, batch).Close()
	})
}

// Many emails say nothing that we can read, such as "Tuesday works for me".
// They belong to the application that the rest of their conversation is about.
// A conversation about two applications does not tell us which one.
const linkConversations = `
	INSERT INTO email_links (email_id, application_id, company, role, result)
	SELECT emails.id, known.application_id, '', '', ''
	FROM (
		SELECT thread_id, min(application_id) AS application_id
		FROM email_links JOIN emails ON emails.id = email_id
		WHERE thread_id <> ''
		GROUP BY thread_id HAVING count(DISTINCT application_id) = 1
	) AS known
	JOIN emails USING (thread_id)
	ON CONFLICT (email_id) DO UPDATE SET application_id = excluded.application_id
	WHERE email_links.application_id IS NULL`

// LinkedEmail is one email in the history of an application.
type LinkedEmail struct {
	ID       string
	SentAt   time.Time
	FromName string
	Subject  string
	Result   string // what it seems to say, empty when nothing
}

// Emails returns the emails about an application, newest first.
func (s *Store) Emails(ctx context.Context, id int64) ([]LinkedEmail, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT emails.id, sent_at, coalesce(nullif(from_name, ''), from_address) AS from_name, subject, result
		FROM email_links JOIN emails ON emails.id = email_id
		WHERE application_id = $1 ORDER BY sent_at DESC, emails.id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[LinkedEmail])
}

// CountEmails returns how many emails each application has, by its id.
func (s *Store) CountEmails(ctx context.Context) (map[int64]int, error) {
	rows, err := s.pool.Query(ctx, "SELECT application_id, count(*) FROM email_links WHERE application_id IS NOT NULL GROUP BY 1")
	if err != nil {
		return nil, err
	}
	counts := map[int64]int{}
	var id int64
	var count int
	_, err = pgx.ForEachRow(rows, []any{&id, &count}, func() error {
		counts[id] = count
		return nil
	})
	return counts, err
}
