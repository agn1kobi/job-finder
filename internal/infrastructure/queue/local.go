package queue

import (
	"context"
	"log/slog"
	"time"
)

// Local is for your own computer: it works inside the app, so it stops when you stop the app.
type Local struct {
	Do    func(ctx context.Context, taskID string, part int) error
	Pause time.Duration
}

const localTries = 10

func (q *Local) Add(ctx context.Context, taskID string, part int) error {
	go q.try(context.WithoutCancel(ctx), taskID, part)
	return nil
}

func (q *Local) try(ctx context.Context, taskID string, part int) {
	for try := range localTries {
		err := q.Do(ctx, taskID, part)
		if err == nil {
			return
		}
		slog.Warn("part not done", "task", taskID, "part", part, "error", err)
		time.Sleep(q.Pause << try)
	}
}
