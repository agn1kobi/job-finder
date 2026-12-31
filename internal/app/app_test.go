package app

import (
	"context"
	"errors"
	"io"
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

var ctx = context.Background()

type fakeCollector struct{ downloads int }

func (c *fakeCollector) Email(context.Context, inbox.Progress) (int, error) { return 0, nil }

func (c *fakeCollector) Jobs(context.Context) (health.Result, error) {
	c.downloads++
	return health.Result{}, nil
}

func (c *fakeCollector) Backup(context.Context, io.Writer) error { return nil }

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func newApp(t *testing.T) (*App, *fakeCollector) {
	t.Helper()
	collector := &fakeCollector{}
	return New(testdb.New(t), collector), collector
}

func appWithJob(t *testing.T) *App {
	t.Helper()
	pool := testdb.New(t)
	a := New(pool, &fakeCollector{})
	example := testdb.AddCompany(t, pool, company.Board{Sponsor: vacancy.Sponsor{Name: "Example", KvK: "1"}})
	job := vacancy.Job{Role: "Backend Engineer", Location: "Utrecht", URL: "https://example.com/1"}
	must(t, a.jobs.Save(ctx, []company.Fetched{{Board: example, Jobs: []vacancy.Job{job}}}))
	return a
}

func findJobs(t *testing.T, a *App) []string {
	t.Helper()
	ids, err := a.FindJobs(ctx)
	must(t, err)
	return ids
}

func TestFindJobsReturnsTheNewApplications(t *testing.T) {
	a := appWithJob(t)
	ids := findJobs(t, a)
	if len(ids) != 1 {
		t.Fatalf("got %v, want one", ids)
	}
	if history, err := a.History(ctx, ids[0]); err != nil || history.App.Role != "Backend Engineer" {
		t.Errorf("got %+v and %v", history.App, err)
	}
}

func TestFindJobsAddsAJobOnlyOnce(t *testing.T) {
	a := appWithJob(t)
	findJobs(t, a)
	if ids := findJobs(t, a); len(ids) != 0 {
		t.Errorf("got %v again", ids)
	}
}

func TestFindJobsDownloadsOnlyWhenTheJobsAreOld(t *testing.T) {
	for name, tt := range map[string]struct {
		age  time.Duration
		want int
	}{"fresh": {time.Hour, 0}, "old": {jobsStayFresh + time.Hour, 1}} {
		t.Run(name, func(t *testing.T) {
			a, collector := newApp(t)
			must(t, a.runs.Record(ctx, health.Fetch, func() (health.Result, error) { return health.Result{Found: 1}, nil }))
			a.Now = func() time.Time { return time.Now().Add(tt.age) }
			findJobs(t, a)
			if collector.downloads != tt.want {
				t.Errorf("downloaded %d times, want %d", collector.downloads, tt.want)
			}
		})
	}
}

func TestOnlyOneLongJobAtATime(t *testing.T) {
	a, _ := newApp(t)
	a.working.Lock()
	for name, work := range map[string]func() error{
		"email":  func() error { _, err := a.CheckEmail(ctx, nil); return err },
		"jobs":   func() error { _, err := a.FindJobs(ctx); return err },
		"backup": func() error { return a.Backup(ctx, io.Discard) },
	} {
		t.Run(name, func(t *testing.T) {
			if err := work(); !errors.Is(err, ErrBusy) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestMoveToReturnsTheChangedApplication(t *testing.T) {
	a := appWithJob(t)
	changed, err := a.MoveTo(ctx, findJobs(t, a)[0], application.Applied)
	if err != nil || changed.Stage != application.Applied {
		t.Errorf("got %+v and %v", changed, err)
	}
}

func TestMoveToAnUnknownApplication(t *testing.T) {
	a, _ := newApp(t)
	if _, err := a.MoveTo(ctx, "no id", application.Applied); !errors.Is(err, application.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestApplicationsSayWhatYouCanDo(t *testing.T) {
	a := appWithJob(t)
	findJobs(t, a)
	items, err := a.Applications(ctx)
	must(t, err)
	if got := items[0].Next; !slices.Equal(got, []application.Stage{application.Applied, application.Skipped}) {
		t.Errorf("got %v", got)
	}
}

func TestFindJobsSuggestsAnotherRoleWhereYouApplied(t *testing.T) {
	a := appWithJob(t)
	err := a.log.Update(ctx, func(log *application.Log) error {
		log.Applications = append(log.Applications, &application.Application{Company: "Example", Role: "Another Role", Stage: application.Applied})
		return nil
	})
	must(t, err)
	if ids := findJobs(t, a); len(ids) != 1 {
		t.Errorf("got %v, want the job", ids)
	}
}
