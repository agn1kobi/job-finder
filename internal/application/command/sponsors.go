package command

import (
	"context"
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

// Each part is saved before the next one starts, so not much is lost when the page is closed.
const searchTogether = 100

// DownloadRegister gives how many companies are on the sponsor register.
func (c *Commands) DownloadRegister(ctx context.Context) (count int, err error) {
	err = c.one("register", func() error {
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

// FindWebsites looks for the jobs pages of the companies that are due for a search. It starts nothing
// new after the limit, and then more is true: call it again to go on.
func (c *Commands) FindWebsites(ctx context.Context, limit time.Duration, progress Progress) (checked int, more bool, err error) {
	err = c.one("websites", func() error {
		all, err := c.Companies.Searched(ctx)
		if err != nil {
			return err
		}
		todo := company.Due(all)
		company.TechFirst(todo)
		checked, err = c.searchUntil(ctx, c.Now().Add(limit), todo, progress)
		more = checked < len(todo)
		return err
	})
	return checked, more, err
}

func (c *Commands) searchUntil(ctx context.Context, end time.Time, todo []company.Searched, progress Progress) (checked int, err error) {
	for part := range slices.Chunk(todo, searchTogether) {
		if c.Now().After(end) {
			break
		}
		if err := c.Companies.SaveFound(ctx, c.searchAll(part)); err != nil {
			return checked, err
		}
		checked += len(part)
		if err := progress(checked, len(todo)); err != nil {
			return checked, err
		}
	}
	return checked, nil
}

func (c *Commands) searchAll(companies []company.Searched) []company.Found {
	sponsors := make([]vacancy.Sponsor, len(companies))
	for i, one := range companies {
		sponsors[i] = one.Sponsor
	}
	found := c.Websites.Search(sponsors)
	for i, one := range companies {
		found[i] = one.Improve(found[i])
	}
	return found
}

// CorrectWebsite saves the website first, because the search for its jobs page can fail. That search
// goes on when you close the page.
func (c *Commands) CorrectWebsite(ctx context.Context, id, typed string) error {
	address, err := company.WebsiteAddress(typed)
	if err != nil {
		return err
	}
	return c.one("website "+id, func() error {
		ctx := context.WithoutCancel(ctx)
		known, err := c.Companies.Find(ctx, id)
		if err != nil {
			return err
		}
		found := company.Found{Board: company.Board{Sponsor: known.Sponsor}, Website: address, Proof: company.ProofYou}
		if err := c.Companies.SaveFound(ctx, []company.Found{found}); err != nil {
			return err
		}
		board, err := c.Websites.JobsPageAt(known.Sponsor, address)
		if err != nil {
			return company.ErrUnreadableWebsite
		}
		found.Kind, found.Slug = board.Kind, board.Slug
		return c.Companies.SaveFound(ctx, []company.Found{found})
	})
}
