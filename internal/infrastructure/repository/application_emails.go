package repository

import (
	"context"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/infrastructure/database"
)

// ReadEmails needs all stored emails, because it replaces all links. An email stays at its application.
func (s *Applications) ReadEmails(ctx context.Context, updates []mail.Update) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "LOCK TABLE email_links IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		if err := addDecisions(ctx, tx, updates); err != nil {
			return err
		}
		conversations, err := pairs(ctx, tx, "SELECT id, thread_id FROM emails")
		if err != nil {
			return err
		}
		var links []application.Link
		err = update(ctx, tx, func(log *application.Log) error {
			links = log.Read(updates, conversations)
			return nil
		})
		if err != nil {
			return err
		}
		return saveLinks(ctx, tx, links)
	})
}

// addDecisions tells for each email what was decided about it before.
func addDecisions(ctx context.Context, tx pgx.Tx, updates []mail.Update) error {
	chosen, err := pairs(ctx, tx, "SELECT email_id, application_id::text FROM chosen_emails")
	if err != nil {
		return err
	}
	earlier, err := pairs(ctx, tx, "SELECT email_id, application_id::text FROM email_links WHERE application_id IS NOT NULL")
	if err != nil {
		return err
	}
	ignored, err := pairs(ctx, tx, "SELECT email_id, email_id FROM rejected_emails")
	if err != nil {
		return err
	}
	for i := range updates {
		id := updates[i].Email.ID
		updates[i].ChosenID, updates[i].EarlierID, updates[i].Ignored = chosen[id], earlier[id], ignored[id] != ""
	}
	return nil
}

// pairs reads two columns, with the first one as the key.
func pairs(ctx context.Context, db querier, sql string) (map[string]string, error) {
	rows, err := db.Query(ctx, sql)
	if err != nil {
		return nil, err
	}
	found := map[string]string{}
	var key, value string
	_, err = pgx.ForEachRow(rows, []any{&key, &value}, func() error {
		found[key] = value
		return nil
	})
	return found, err
}

func saveLinks(ctx context.Context, tx pgx.Tx, links []application.Link) error {
	batch := &pgx.Batch{}
	batch.Queue("DELETE FROM email_links")
	for _, link := range links {
		update, id := link.Update, ""
		if link.Application != nil {
			id = link.Application.ID
		}
		batch.Queue("INSERT INTO email_links (email_id, application_id, company, role, result) VALUES ($1, nullif($2, '')::uuid, $3, $4, $5)",
			update.Email.ID, id, database.CleanText(update.Company), database.CleanText(update.Role), string(update.Result))
	}
	return tx.SendBatch(ctx, batch).Close()
}

// Unclear has the emails that wait until you say which application they are about.
func (s *Applications) Unclear(ctx context.Context) ([]mail.Update, error) {
	rows, err := s.pool.Query(ctx, selectUpdates+`
		WHERE result <> '' AND application_id IS NULL AND NOT EXISTS (SELECT 1 FROM rejected_emails WHERE rejected_emails.email_id = emails.id)
		ORDER BY sent_at DESC, emails.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, toUpdate)
}

const selectUpdates = `
	SELECT emails.id, sent_at, from_name, from_address, subject, body, company, role, result, coalesce(application_id::text, '')
	FROM email_links JOIN emails ON emails.id = email_id`

func toUpdate(row pgx.CollectableRow) (u mail.Update, err error) {
	err = row.Scan(&u.Email.ID, &u.Email.Date, &u.Email.FromName, &u.Email.FromAddress, &u.Email.Subject, &u.Email.Body, &u.Company, &u.Role, &u.Result, &u.EarlierID)
	return u, err
}

func (s *Applications) Ignore(ctx context.Context, email string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO rejected_emails (email_id) SELECT id FROM emails WHERE id = $1
		ON CONFLICT DO NOTHING`, email)
	return err
}

// Emails also has those that were about a duplicate before you marked it.
func (s *Applications) Emails(ctx context.Context, id string) ([]mail.Linked, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT emails.id, sent_at, coalesce(nullif(from_name, ''), from_address) AS from_name, subject, result
		FROM email_links JOIN emails ON emails.id = email_id JOIN applications ON applications.id = application_id
		WHERE coalesce(original_id, applications.id) = $1 ORDER BY sent_at DESC, emails.id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[mail.Linked])
}

func (s *Applications) CountEmails(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT coalesce(original_id, applications.id), count(*)
		FROM email_links JOIN applications ON applications.id = application_id GROUP BY 1`)
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	var id string
	var count int
	_, err = pgx.ForEachRow(rows, []any{&id, &count}, func() error {
		counts[id] = count
		return nil
	})
	return counts, err
}
