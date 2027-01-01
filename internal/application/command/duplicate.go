package command

import (
	"context"

	"github.com/agn1kobi/job-finder/internal/domain/application"
)

// MarkDuplicate gives the id of the original. When you choose a duplicate, that is the original of it.
func (c *Commands) MarkDuplicate(ctx context.Context, id, of string) (originalID string, err error) {
	err = c.Applications.Update(ctx, func(log *application.Log) error {
		original, err := log.MarkDuplicate(id, of)
		if err != nil {
			return err
		}
		originalID = original.ID
		return nil
	})
	return originalID, err
}

func (c *Commands) UnmarkDuplicate(ctx context.Context, id string) error {
	return c.Applications.Update(ctx, func(log *application.Log) error { return log.UnmarkDuplicate(id) })
}
