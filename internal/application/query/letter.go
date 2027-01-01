package query

import (
	"context"

	"github.com/agn1kobi/job-finder/internal/domain/letter"
)

type Letter struct {
	Company, Role, Link string
	Job, Text           string
	Question            string // for a model, empty without a job
}

func (q *Queries) Letter(ctx context.Context, id string) (Letter, error) {
	log, err := q.Applications.Load(ctx)
	if err != nil {
		return Letter{}, err
	}
	row, err := log.Find(id)
	if err != nil {
		return Letter{}, err
	}
	saved, err := q.Letters.Find(ctx, id)
	return Letter{
		Company: row.Company, Role: row.Role, Link: row.Address(), Job: saved.Job, Text: saved.Text,
		Question: letter.Question(row.Company, row.Role, saved.Job),
	}, err
}
