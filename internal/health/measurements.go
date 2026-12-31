package health

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
)

type Measurement struct {
	Name    string
	Percent float64
	Before  float64
	Commit  string
	Age     string
}

func (s *Store) Measurements(ctx context.Context, now time.Time) ([]Measurement, error) {
	rows, err := s.pool.Query(ctx, `
		SELECT DISTINCT ON (name) name, percent,
			lag(percent, 1, 0) OVER (PARTITION BY name ORDER BY id),  commit, measured_at
		FROM measurements ORDER BY name, id DESC`)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (m Measurement, err error) {
		var measured time.Time
		err = row.Scan(&m.Name, &m.Percent, &m.Before, &m.Commit, &measured)
		m.Age = ageOf(measured, now)
		return m, err
	})
}
