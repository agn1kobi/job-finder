package command

import (
	"context"
	"errors"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/domain/work"
)

// A part is short, because the queue does one at a time: a check of the email must not wait long
// behind a search of hours. Google Cloud also ends a request after five minutes.
const (
	websitesPart = time.Minute
	jobsPart     = time.Minute
	emailPart    = 4 * time.Minute
)

// StartWork starts nothing when this work already runs, and puts work that got lost back in the queue.
func (c *Commands) StartWork(ctx context.Context, kind string) error {
	return c.start(ctx, work.Kind(kind), "")
}

func (c *Commands) StartFindingJobs(ctx context.Context, roleType string) error {
	if err := vacancy.CheckType(roleType); err != nil {
		return err
	}
	return c.start(ctx, work.Jobs, roleType)
}

func (c *Commands) start(ctx context.Context, kind work.Kind, roleType string) error {
	task, isNew, err := c.Tasks.Start(ctx, kind, roleType)
	if err != nil || !isNew && !task.IsLost(c.Now()) {
		return err
	}
	if err := c.Queue.Add(ctx, task.ID, task.Part); err != nil {
		now := c.Now()
		task.Problem, task.FinishedAt = "It could not start: "+err.Error(), &now
		return errors.Join(err, c.Tasks.Save(ctx, task))
	}
	return c.Tasks.Save(ctx, task)
}

// DoPart does one part, next to the parts of other work. The queue asks for it again when this gives an error.
func (c *Commands) DoPart(ctx context.Context, id string, part int) error {
	return c.one(id, func() error {
		task, err := c.Tasks.Find(ctx, id)
		if err != nil {
			return err
		}
		if todo, err := task.Accept(part); !todo {
			return err
		}
		return c.do(ctx, task)
	})
}

func (c *Commands) do(ctx context.Context, task work.Task) error {
	task.Waiting = false
	if err := c.Tasks.Save(ctx, task); err != nil {
		return err
	}
	more, problem := c.workOn(ctx, &task)
	if more && problem == nil {
		// Before it is saved: when this fails, the same part is asked for again.
		problem = c.Queue.Add(ctx, task.ID, task.Part+1)
	}
	if problem != nil {
		return c.failed(ctx, task, problem)
	}
	if more {
		task.NextPart()
	} else {
		task.Finish(c.Now())
	}
	return c.Tasks.Save(ctx, task)
}

func (c *Commands) failed(ctx context.Context, task work.Task, problem error) error {
	task.Fail(problem, c.Now())
	if err := c.Tasks.Save(ctx, task); err != nil || task.IsRunning() {
		return errors.Join(problem, err)
	}
	return nil // it gave up, so the queue must not ask again
}

func (c *Commands) workOn(ctx context.Context, task *work.Task) (more bool, err error) {
	before := task.Done
	progress := func(done, total int) error {
		task.Done, task.Total = before+done, before+total
		return c.Tasks.Save(ctx, *task)
	}
	switch task.Kind {
	case work.Email:
		return c.checkEmail(ctx, task, progress)
	case work.Websites:
		_, more, err = c.FindWebsites(ctx, websitesPart, progress)
		task.Found = task.Done
		return more, err
	case work.Jobs:
		ids, more, err := c.FindJobs(ctx, task.RoleType, jobsPart, progress)
		task.Found = len(ids)
		return more, err
	}
	return false, errors.New("unknown work: " + string(task.Kind))
}

func (c *Commands) checkEmail(ctx context.Context, task *work.Task, progress Progress) (more bool, err error) {
	ctx, stop := context.WithTimeout(ctx, emailPart)
	defer stop()
	added, err := c.CheckEmail(ctx, progress)
	task.Found += added
	if errors.Is(err, context.DeadlineExceeded) && added > 0 {
		return true, nil
	}
	return false, err
}
