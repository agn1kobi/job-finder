package applog

import (
	"context"
	"errors"
	"slices"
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

// Updates returns what the linked emails say, without those you rejected. It
// leaves out the text of the emails, because it is long: see Texts.
func (s *Store) Updates(ctx context.Context) ([]mail.Update, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT emails.id, sent_at, from_name, from_address, subject, company, role, result
		FROM email_links JOIN emails ON emails.id = email_id
		WHERE result <> '' AND NOT EXISTS (SELECT 1 FROM rejected_emails WHERE rejected_emails.email_id = emails.id)
		ORDER BY sent_at, emails.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (u mail.Update, err error) {
		err = row.Scan(&u.Email.ID, &u.Email.Date, &u.Email.FromName, &u.Email.FromAddress, &u.Email.Subject, &u.Company, &u.Role, &u.Result)
		return u, err
	})
}

// Texts returns the text of emails, by id.
func (s *Store) Texts(ctx context.Context, ids []string) (map[string]string, error) {
	rows, err := s.pool.Query(ctx, "SELECT id, body FROM emails WHERE id = ANY($1)", ids)
	if err != nil {
		return nil, err
	}
	texts := map[string]string{}
	var id, body string
	_, err = pgx.ForEachRow(rows, []any{&id, &body}, func() error {
		texts[id] = body
		return nil
	})
	return texts, err
}

// ErrNothingToChange means that something else changed the application first.
var ErrNothingToChange = errors.New("these emails change nothing anymore")

// Accept writes what these emails say into the log, and nothing else.
func (s *Store) Accept(ctx context.Context, ids []string) (*Application, error) {
	updates, err := s.Updates(ctx)
	if err != nil {
		return nil, err
	}
	updates = slices.DeleteFunc(updates, func(u mail.Update) bool { return !slices.Contains(ids, u.Email.ID) })
	var changed *Application
	err = s.Update(ctx, func(log *Log) error {
		changes, _ := log.Apply(updates)
		if len(changes) != 1 {
			return ErrNothingToChange
		}
		changed = changes[0].After
		return nil
	})
	if err != nil {
		return nil, err
	}
	// The application can be new, so its emails had nothing to link to before.
	_, err = s.pool.Exec(ctx, "UPDATE email_links SET application_id = $1 WHERE email_id = ANY($2)", changed.ID, ids)
	return changed, err
}

// Reject remembers that these emails must not change anything.
func (s *Store) Reject(ctx context.Context, ids []string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO rejected_emails (email_id) SELECT id FROM emails WHERE id = ANY($1)
		ON CONFLICT DO NOTHING`, ids)
	return err
}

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
