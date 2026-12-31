package repository

import (
	"context"
	"slices"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func (s *Applications) Place(ctx context.Context, email string, place func(*application.Log, mail.Update) (*application.Application, error)) (placed *application.Application, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		updates, err := readUpdates(ctx, tx)
		if err != nil {
			return err
		}
		i := slices.IndexFunc(updates, func(u mail.Update) bool { return u.Email.ID == email })
		if i < 0 {
			return application.ErrNothingToChange
		}
		err = update(ctx, tx, func(log *application.Log) (err error) {
			placed, err = place(log, updates[i])
			return err
		})
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, "UPDATE email_links SET application_id = $2 WHERE email_id = $1", email, placed.ID); err != nil {
			return err
		}
		_, err = tx.Exec(ctx, `
			INSERT INTO chosen_emails (email_id, application_id) VALUES ($1, $2)
			ON CONFLICT (email_id) DO UPDATE SET application_id = excluded.application_id`, email, placed.ID)
		return err
	})
	return placed, err
}

func chosenEmails(ctx context.Context, db querier) (map[string]string, error) {
	rows, err := db.Query(ctx, "SELECT email_id, application_id FROM chosen_emails")
	if err != nil {
		return nil, err
	}
	chosen := map[string]string{}
	var email, id string
	_, err = pgx.ForEachRow(rows, []any{&email, &id}, func() error {
		chosen[email] = id
		return nil
	})
	return chosen, err
}
