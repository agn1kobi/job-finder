package command

import (
	"context"
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
)

// Each part is saved before the next one starts, so not much is lost when the page is closed.
const searchTogether = 50

// DownloadRegister gives how many companies are on the sponsor register.
func (c *Commands) DownloadRegister(ctx context.Context) (count int, err error) {
	err = c.one(func() error {
		return c.Runs.Record(ctx, health.Register, func() (health.Result, error) {
			sponsors, err := c.Register.Sponsors()
			if err != nil {
				return health.Result{}, err
			}
			count = len(sponsors)
			return health.Result{Found: count}, c.Companies.SaveRegister(ctx, sponsors)
		})
	})
	return count, err
}

// FindWebsites looks for the jobs pages of the companies that were never checked. It starts nothing
// new after the limit, and then more is true: call it again to go on.
func (c *Commands) FindWebsites(ctx context.Context, limit time.Duration, progress Progress) (checked int, more bool, err error) {
	err = c.one(func() error {
		todo, err := c.Companies.Unchecked(ctx)
		if err != nil {
			return err
		}
		company.TechFirst(todo)
		end := c.Now().Add(limit)
		for part := range slices.Chunk(todo, searchTogether) {
			if c.Now().After(end) {
				more = true
				return nil
			}
			if err := c.Companies.SaveFound(ctx, c.Websites.Search(part)); err != nil {
				return err
			}
			checked += len(part)
			progress(checked, len(todo))
		}
		return nil
	})
	return checked, more, err
}
