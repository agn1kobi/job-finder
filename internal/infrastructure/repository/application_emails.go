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
		for i := range updates {
			updates[i].ChosenID = chosen[updates[i].Email.ID]
		}
		conversations, err := conversations(ctx, tx)
		if err != nil {
			return err
		}
		return saveLinks(ctx, tx, log.Link(updates, conversations))
	})
}

func conversations(ctx context.Context, db querier) (map[string]string, error) {
	rows, err := db.Query(ctx, "SELECT id, thread_id FROM emails")
	if err != nil {
		return nil, err
	}
	found := map[string]string{}
	var id, conversation string
	_, err = pgx.ForEachRow(rows, []any{&id, &conversation}, func() error {
		found[id] = conversation
		return nil
	})
	return found, err
}

func saveLinks(ctx context.Context, tx pgx.Tx, links []application.Link) error {
	batch := &pgx.Batch{}
	batch.Queue("DELETE FROM email_links")
	for _, link := range links {
		update := link.Update
		batch.Queue("INSERT INTO email_links (email_id, application_id, company, role, result) VALUES ($1, nullif($2, '')::uuid, $3, $4, $5)",
			update.Email.ID, link.ApplicationID, database.CleanText(update.Company), database.CleanText(update.Role), string(update.Result))
	}
	return tx.SendBatch(ctx, batch).Close()
}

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
