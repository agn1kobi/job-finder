package query

import (
	"context"
	"fmt"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/letter"
)

type Letter struct {
	Company, Role, Link string
	Instructions        string // for a model
}

func (q *Queries) Letter(ctx context.Context, id string) (Letter, error) {
	row, err := q.find(ctx, id)
	if err != nil {
		return Letter{}, err
	}
	return Letter{row.Company, row.Role, row.Address(), letter.Instructions(row.Company, row.Role)}, nil
}

// JobText reads the page of the job, and stores nothing.
func (q *Queries) JobText(ctx context.Context, id string) (string, error) {
	row, err := q.find(ctx, id)
	if err != nil {
		return "", err
	}
	if row.Address() == "" {
		return "", letter.ErrNoLink
	}
	text, err := q.JobPages.JobText(row.Address())
	if err != nil {
		return "", fmt.Errorf("%w (%w)", letter.ErrUnreadable, err)
	}
	return text, nil
}

func (q *Queries) find(ctx context.Context, id string) (*application.Application, error) {
	log, err := q.Applications.Load(ctx)
	if err != nil {
		return nil, err
	}
	return log.Find(id)
}
