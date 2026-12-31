package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

type fakeCollector struct {
	emails int
	err    error
	during func()
}

func (c *fakeCollector) Email(_ context.Context, progress inbox.Progress) (int, error) {
	progress(1, 2)
	return c.emails, c.err
}

func (c *fakeCollector) Jobs(context.Context) (health.Result, error) {
	if c.during != nil {
		c.during()
	}
	return health.Result{}, c.err
}

func (c *fakeCollector) Backup(_ context.Context, w io.Writer) error {
	if c.err != nil {
		return c.err
	}
	_, err := io.WriteString(w, "all rows")
	return err
}

func addJob(t *testing.T, api *testAPI) {
	t.Helper()
	api.exec(t, "INSERT INTO companies (id, name, kvk) VALUES ($1, 'New Company', '')", testdb.ID(1))
	api.exec(t, "INSERT INTO jobs (company_id, role, url, location) VALUES ($1, 'Backend Engineer', 'https://example.com/2', 'Utrecht')", testdb.ID(1))
}

func TestFindJobsAnswersWithTheNewApplications(t *testing.T) {
	api := newAPI(t)
	addJob(t, api)
	got := decode[foundJobs](t, api.ask(http.MethodPost, "/api/jobs/find", ""))
	if rows := api.stored(t); len(got.Added) != 1 || len(rows) != 1 || rows[0].ID != got.Added[0] {
		t.Errorf("got %v, and %d are stored", got.Added, len(rows))
	}
}

func TestFindJobsWithoutNewOnes(t *testing.T) {
	if got := newAPI(t).ask(http.MethodPost, "/api/jobs/find", "").Body.String(); got != `{"added":[]}` {
		t.Errorf("got %s", got)
	}
}

func TestASecondClickIsRefusedWhileTheFirstOneWorks(t *testing.T) {
	api := newAPI(t)
	api.collector.during = func() {
		wantProblem(t, api.ask(http.MethodPost, "/api/backup", ""), http.StatusConflict, "still being worked on")
	}
	api.ask(http.MethodPost, "/api/jobs/find", "")
}

func TestCheckEmailSendsItsProgressAndThenTheResult(t *testing.T) {
	for name, tt := range map[string]struct {
		added int
		err   error
		want  string
	}{
		"done":                 {2, nil, `{"added":2,"more":false}`},
		"no time for the rest": {2, context.DeadlineExceeded, `{"added":2,"more":true}`},
		"failed":               {0, errors.New("Gmail is down"), `{"problem":"Gmail is down"}`},
	} {
		t.Run(name, func(t *testing.T) {
			api := newAPI(t)
			api.collector.emails, api.collector.err = tt.added, tt.err
			answer := api.ask(http.MethodPost, "/api/email/check", "")
			if want := `{"done":1,"total":2}` + "\n" + tt.want + "\n"; answer.Body.String() != want {
				t.Errorf("got  %s\nwant %s", answer.Body, want)
			}
			if !answer.Flushed {
				t.Error("the browser sees nothing until everything is done")
			}
		})
	}
}

func TestBackupIsAFile(t *testing.T) {
	answer := newAPI(t).ask(http.MethodPost, "/api/backup", "")
	if name := answer.Header().Get("Content-Disposition"); answer.Body.String() != "all rows" || name != `attachment; filename="job-finder-2026-12-30.dump"` {
		t.Errorf("got %s as %s", answer.Body, name)
	}
}

func TestABackupThatFailsIsNotAFile(t *testing.T) {
	api := newAPI(t)
	api.collector.err = errors.New("disk full")
	answer := api.ask(http.MethodPost, "/api/backup", "")
	wantProblem(t, answer, http.StatusInternalServerError, "Something went wrong")
	if answer.Header().Get("Content-Disposition") != "" {
		t.Error("the browser would save the problem as a backup")
	}
}

func TestOnlyAClickStartsWork(t *testing.T) {
	api := newAPI(t)
	for _, path := range []string{"/api/jobs/find", "/api/email/check", "/api/backup"} {
		if got := api.ask(http.MethodGet, path, "").Code; got != http.StatusMethodNotAllowed {
			t.Errorf("%s: got %d", path, got)
		}
	}
}
