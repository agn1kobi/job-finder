package command

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/domain/work"
)

// fakeQueue remembers what was asked, so that a test does the parts itself.
type fakeQueue struct {
	id    string
	parts []int
	err   error
}

func (q *fakeQueue) Add(_ context.Context, id string, part int) error {
	if q.err == nil {
		q.id, q.parts = id, append(q.parts, part)
	}
	return q.err
}

func withQueue(c testCommands) (testCommands, *fakeQueue) {
	queue := &fakeQueue{}
	c.Queue = queue
	return c, queue
}

func latest(t *testing.T, c testCommands) work.Task {
	t.Helper()
	tasks, err := c.Tasks.Latest(ctx)
	if err != nil || len(tasks) != 1 {
		t.Fatalf("got %v and %v", tasks, err)
	}
	return tasks[0]
}

func TestAClickOnlyPutsTheWorkInTheQueue(t *testing.T) {
	c, queue := withQueue(newCommands(t))
	must(t, c.StartWork(ctx, "email"))
	if task := latest(t, c); len(queue.parts) != 1 || !task.IsRunning() || task.Done != 0 {
		t.Errorf("got %v and %+v", queue.parts, task)
	}
}

func TestASecondClickStartsNothing(t *testing.T) {
	c, queue := withQueue(newCommands(t))
	must(t, c.StartWork(ctx, "email"))
	must(t, c.StartWork(ctx, "email"))
	if len(queue.parts) != 1 {
		t.Errorf("got %v", queue.parts)
	}
}

func TestAClickRevivesLostWork(t *testing.T) {
	c, queue := withQueue(newCommands(t))
	must(t, c.StartWork(ctx, "email"))
	c.Now = func() time.Time { return time.Now().Add(time.Hour) }
	must(t, c.StartWork(ctx, "email"))
	if len(queue.parts) != 2 {
		t.Errorf("got %v", queue.parts)
	}
}

func TestWorkThatCannotStart(t *testing.T) {
	c, queue := withQueue(newCommands(t))
	queue.err = errors.New("no permission")
	if err := c.StartWork(ctx, "email"); err == nil {
		t.Error("no error")
	}
	if task := latest(t, c); task.IsRunning() || task.Problem == "" {
		t.Errorf("got %+v", task)
	}
}

func TestEachKindOfWorkFinishes(t *testing.T) {
	for kind, found := range map[string]int{"email": 1, "jobs": 1, "websites": 1} {
		t.Run(kind, func(t *testing.T) {
			c, queue := withQueue(commandsWithJob(t))
			c.Websites = &fakeWebsites{}
			must(t, c.StartWork(ctx, kind))
			must(t, c.DoPart(ctx, queue.id, 0))
			if task := latest(t, c); task.IsRunning() || task.Found != found {
				t.Errorf("got %+v", task)
			}
		})
	}
}

func TestALongSearchGoesOnInTheNextPart(t *testing.T) {
	c, queue := withQueue(commandsWithRegister(t, 3*searchTogether))
	must(t, c.StartWork(ctx, "websites"))
	must(t, c.DoPart(ctx, queue.id, 0))
	if task := latest(t, c); !task.IsRunning() || task.Done != 2*searchTogether || task.Total != 3*searchTogether {
		t.Errorf("after one part: %+v", task)
	}
	must(t, c.DoPart(ctx, queue.id, 1))
	if task := latest(t, c); task.IsRunning() || task.Done != 3*searchTogether {
		t.Errorf("at the end: %+v", task)
	}
}

// jobsDuringSearch does the work of another click while it searches.
type jobsDuringSearch struct {
	fakeWebsites
	click func()
}

func (w *jobsDuringSearch) Search(sponsors []vacancy.Sponsor) []company.Found {
	w.click()
	return w.fakeWebsites.Search(sponsors)
}

func TestJobsDoNotWaitForTheSearch(t *testing.T) {
	c, queue := withQueue(commandsWithJob(t))
	must(t, c.StartWork(ctx, "websites"))
	search := queue.id
	c.Websites = &jobsDuringSearch{click: func() {
		must(t, c.StartWork(ctx, "jobs"))
		must(t, c.DoPart(ctx, queue.id, 0))
	}}
	must(t, c.DoPart(ctx, search, 0))
	if log := loadLog(t, c); len(log.Applications) != 1 {
		t.Errorf("got %d jobs", len(log.Applications))
	}
}

func TestWorkWaitsUntilItsFirstPart(t *testing.T) {
	c, queue := withQueue(newCommands(t))
	must(t, c.StartWork(ctx, "email"))
	if !latest(t, c).Waiting {
		t.Error("it does not wait")
	}
	must(t, c.DoPart(ctx, queue.id, 0))
	if latest(t, c).Waiting {
		t.Error("it still waits")
	}
}

func TestAPartIsDoneOnlyOnce(t *testing.T) {
	c, queue := withQueue(newCommands(t))
	must(t, c.StartWork(ctx, "email"))
	must(t, c.DoPart(ctx, queue.id, 0))
	must(t, c.DoPart(ctx, queue.id, 0))
	if task := latest(t, c); task.Found != 1 {
		t.Errorf("got %+v", task)
	}
}

func TestAPartThatFailsIsAskedAgain(t *testing.T) {
	c, queue := withQueue(newCommands(t))
	c.Inbox = failingInbox{}
	must(t, c.StartWork(ctx, "email"))
	if err := c.DoPart(ctx, queue.id, 0); err == nil {
		t.Error("the queue thinks it is done")
	}
	if task := latest(t, c); !task.IsRunning() || task.Problem != "Gmail is down" {
		t.Errorf("got %+v", task)
	}
}

type failingInbox struct{ mail.Inbox }

func (failingInbox) Download(context.Context, func(context.Context, []string) ([]string, error), func([]mail.Message, int) error) error {
	return errors.New("Gmail is down")
}

func TestWorkRemembersTheTypeOfRole(t *testing.T) {
	c, queue := withQueue(commandsWithJob(t))
	must(t, c.StartFindingJobs(ctx, "data"))
	must(t, c.DoPart(ctx, queue.id, 0))
	if task := latest(t, c); task.IsRunning() || task.Found != 0 {
		t.Errorf("got %+v, but the only job is a software job", task)
	}
}
