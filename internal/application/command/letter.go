package command

import (
	"context"
	"fmt"

	"github.com/agn1kobi/job-finder/internal/domain/letter"
)

func (c *Commands) SaveLetter(ctx context.Context, id, job, text string) error {
	if _, err := c.addressOf(ctx, id); err != nil {
		return err
	}
	return c.Letters.Save(ctx, id, letter.Letter{Job: job, Text: text})
}

// ReadJob saves what the page of the job says, and keeps the letter.
func (c *Commands) ReadJob(ctx context.Context, id string) error {
	address, err := c.addressOf(ctx, id)
	if err != nil {
		return err
	}
	if address == "" {
		return letter.ErrNoLink
	}
	job, err := c.JobPages.JobText(address)
	if err != nil {
		return fmt.Errorf("%w (%w)", letter.ErrUnreadable, err)
	}
	saved, err := c.Letters.Find(ctx, id)
	if err != nil {
		return err
	}
	saved.Job = job
	return c.Letters.Save(ctx, id, saved)
}

func (c *Commands) addressOf(ctx context.Context, id string) (string, error) {
	log, err := c.Applications.Load(ctx)
	if err != nil {
		return "", err
	}
	row, err := log.Find(id)
	if err != nil {
		return "", err
	}
	return row.Address(), nil
}
