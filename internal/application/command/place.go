package command

import (
	"context"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func (c *Commands) PlaceEmail(ctx context.Context, email, id string) error {
	_, err := c.Applications.Place(ctx, email, func(log *application.Log, update mail.Update) (*application.Application, error) {
		return log.Place(update, id)
	})
	return err
}

// AddFromEmail gives the id of the new application.
func (c *Commands) AddFromEmail(ctx context.Context, email, company, role string) (string, error) {
	added, err := c.Applications.Place(ctx, email, func(log *application.Log, update mail.Update) (*application.Application, error) {
		return log.AddFrom(update, company, role)
	})
	if err != nil {
		return "", err
	}
	return added.ID, nil
}
