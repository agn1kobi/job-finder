// Package work is for what a click starts and takes minutes or hours. It is done in parts, and a
// queue asks for each part, so it goes on after the page is closed.
package work

import (
	"context"
	"errors"
	"time"
)

type Kind string

const (
	Email    Kind = "email"
	Jobs     Kind = "jobs"
	Websites Kind = "websites"
)

type Task struct {
	ID         string
	Kind       Kind
	Part       int // the one that is next
	Tries      int // of this part
	Done       int
	Total      int
	Found      int
	Problem    string
	StartedAt  time.Time
	TouchedAt  time.Time
	FinishedAt *time.Time
	Waiting    bool   // in the queue, before its first part
	RoleType   string // only for Jobs
}

const (
	maxTries = 6
	// The queue waits at most five minutes before it tries again, so after this it lost the task.
	lostAfter = 20 * time.Minute
)

var (
	ErrNotFound = errors.New("this work does not exist")
	ErrTooEarly = errors.New("the part before this one is not done yet")
)

func (t *Task) IsRunning() bool { return t.FinishedAt == nil }

func (t *Task) IsLost(now time.Time) bool { return t.IsRunning() && now.Sub(t.TouchedAt) > lostAfter }

// Accept says whether a part must still be done. A queue can ask for the same part twice.
func (t *Task) Accept(part int) (todo bool, err error) {
	if part > t.Part {
		return false, ErrTooEarly
	}
	return t.IsRunning() && part == t.Part, nil
}

func (t *Task) NextPart() {
	t.Part++
	t.Tries, t.Problem = 0, ""
}

func (t *Task) Finish(now time.Time) {
	t.FinishedAt, t.Tries, t.Problem = &now, 0, ""
}

// Fail gives up after a few tries.
func (t *Task) Fail(problem error, now time.Time) {
	t.Tries++
	t.Problem = problem.Error()
	if t.Tries >= maxTries {
		t.FinishedAt = &now
	}
}

type Repository interface {
	// Start gives the running task of this kind, and a new one only when there is none.
	Start(ctx context.Context, kind Kind, roleType string) (task Task, isNew bool, err error)
	Find(ctx context.Context, id string) (Task, error)
	Save(ctx context.Context, task Task) error
	Latest(ctx context.Context) ([]Task, error)
}

// Queue asks for a part later, and again when that fails.
type Queue interface {
	Add(ctx context.Context, taskID string, part int) error
}
