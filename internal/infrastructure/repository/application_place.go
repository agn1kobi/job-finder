package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func (s *Applications) Place(ctx context.Context, email string, place func(*application.Log, mail.Update) (*application.Application, error)) (placed *application.Application, err error) {
	err = pgx.BeginFunc(ctx, s.pool, func(tx pgx.Tx) error {
		rows, err := tx.Query(ctx, selectUpdates+" WHERE result <> '' AND emails.id = $1", email)
		if err != nil {
			return err
		}
		read, err := pgx.CollectExactlyOneRow(rows, toUpdate)
		if errors.Is(err, pgx.ErrNoRows) {
			return application.ErrNothingToChange
		}
		if err != nil {
			return err
		}
		err = update(ctx, tx, func(log *application.Log) (err error) {
			placed, err = place(log, read)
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
