package repository

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/infrastructure/database"
)

// This replaces all older links, so updates must come from all stored emails.
func (s *Applications) LinkEmails(ctx context.Context, updates []mail.Update) error {
	return pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, "LOCK TABLE email_links IN SHARE ROW EXCLUSIVE MODE"); err != nil {
			return err
		}
		log, err := load(ctx, tx)
		if err != nil {
			return err
		}
		chosen, err := chosenEmails(ctx, tx)
		if err != nil {
			return err
		}
		batch := &pgx.Batch{}
		batch.Queue("DELETE FROM email_links")
		for _, update := range updates {
			update.ChosenID = chosen[update.Email.ID]
			queueLink(batch, log, update)
		}
		batch.Queue(linkConversations)
		return tx.SendBatch(ctx, batch).Close()
	})
}

func queueLink(batch *pgx.Batch, log *application.Log, update mail.Update) {
	var id *string
	if app, _ := log.ApplicationOf(update); app != nil {
		id = &app.ID
	}
	batch.Queue("INSERT INTO email_links (email_id, application_id, company, role, result) VALUES ($1, $2, $3, $4, $5)",
		update.Email.ID, id, database.CleanText(update.Company), database.CleanText(update.Role), string(update.Result))
}

const linkConversations = `
	INSERT INTO email_links (email_id, application_id, company, role, result)
	SELECT emails.id, known.application_id, '', '', ''
	FROM (
		SELECT thread_id, any_value(application_id) AS application_id
		FROM email_links JOIN emails ON emails.id = email_id
		WHERE thread_id <> ''
		GROUP BY thread_id HAVING count(DISTINCT application_id) = 1
	) AS known
	JOIN emails USING (thread_id)
	ON CONFLICT (email_id) DO UPDATE SET application_id = excluded.application_id
	WHERE email_links.application_id IS NULL`

func (s *Applications) Updates(ctx context.Context) ([]mail.Update, error) {
	return readUpdates(ctx, s.pool)
}

func readUpdates(ctx context.Context, db querier) ([]mail.Update, error) {
	rows, err := db.Query(ctx, `
		SELECT emails.id, sent_at, from_name, from_address, subject, company, role, result,
			coalesce(chosen_emails.application_id::text, '')
		FROM email_links JOIN emails ON emails.id = email_id LEFT JOIN chosen_emails ON chosen_emails.email_id = emails.id
		WHERE result <> '' AND NOT EXISTS (SELECT 1 FROM rejected_emails WHERE rejected_emails.email_id = emails.id)
		ORDER BY sent_at, emails.id`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (u mail.Update, err error) {
		err = row.Scan(&u.Email.ID, &u.Email.Date, &u.Email.FromName, &u.Email.FromAddress, &u.Email.Subject, &u.Company, &u.Role, &u.Result, &u.ChosenID)
		return u, err
	})
}

func (s *Applications) Texts(ctx context.Context, ids []string) (map[string]string, error) {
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

func (s *Applications) Accept(ctx context.Context, ids []string) (changed *application.Application, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		updates, err := readUpdates(ctx, tx)
		if err != nil {
			return err
		}
		updates = slices.DeleteFunc(updates, func(u mail.Update) bool { return !slices.Contains(ids, u.Email.ID) })
		err = update(ctx, tx, func(log *application.Log) (err error) {
			changed, err = log.Accept(updates)
			return err
		})
		if err != nil {
			return err
		}
		_, err = tx.Exec(ctx, "UPDATE email_links SET application_id = $1 WHERE email_id = ANY($2)", changed.ID, ids)
		return err
	})
	return changed, err
}

func (s *Applications) Reject(ctx context.Context, ids []string) error {
	_, err := s.pool.Exec(ctx, `
		INSERT INTO rejected_emails (email_id) SELECT id FROM emails WHERE id = ANY($1)
		ON CONFLICT DO NOTHING`, ids)
	return err
}

func (s *Applications) Emails(ctx context.Context, id string) ([]mail.Linked, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT emails.id, sent_at, coalesce(nullif(from_name, ''), from_address) AS from_name, subject, result
		FROM email_links JOIN emails ON emails.id = email_id
		WHERE application_id = $1 ORDER BY sent_at DESC, emails.id`, id)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, pgx.RowToStructByName[mail.Linked])
}

func (s *Applications) CountEmails(ctx context.Context) (map[string]int, error) {
	rows, err := s.pool.Query(ctx, "SELECT application_id, count(*) FROM email_links WHERE application_id IS NOT NULL GROUP BY 1")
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
