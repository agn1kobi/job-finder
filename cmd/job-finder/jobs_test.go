package main

import (
	"context"
	"net/http"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func exampleBoard(t *testing.T) {
	t.Helper()
	t.Chdir(t.TempDir())
	if err := os.WriteFile(boardsPath, []byte("company,kvk,board,slug\nExample,1,greenhouse,example\n"), 0o600); err != nil {
		t.Fatal(err)
	}
}

type jobSite struct{ down bool }

func (site *jobSite) answer(w http.ResponseWriter, _ *http.Request) {
	if site.down {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	w.Write([]byte(`{"jobs": [{"title": "Backend Engineer", "location": {"name": "Amsterdam"}, "first_published": "2026-12-05T03:57:35Z"}]}`))
}

type commands struct {
	t    *testing.T
	pool *pgxpool.Pool
	site *jobSite
}

func newCommands(t *testing.T) *commands {
	t.Helper()
	exampleBoard(t)
	return &commands{t: t, pool: testdb.New(t), site: &jobSite{}}
}

func (c *commands) fetch() error {
	return fetchJobs(context.Background(), newCollector(c.pool, &http.Client{Transport: fakeweb.Func(c.site.answer)}))
}

func (c *commands) saveJobs() error {
	return showJobs(context.Background(), c.pool, 15, true)
}

func (c *commands) roles() []string {
	c.t.Helper()
	log, err := applog.NewStore(c.pool).Load(context.Background())
	if err != nil {
		c.t.Fatal(err)
	}
	var roles []string
	for _, app := range log.Applications {
		roles = append(roles, app.Role)
	}
	return roles
}

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func TestJobsBeforeTheFirstFetchSaysToFetch(t *testing.T) {
	if err := newCommands(t).saveJobs(); err == nil || !strings.Contains(err.Error(), "fetch") {
		t.Errorf("got %v, want a hint to run fetch", err)
	}
}

func TestSavedJobsAreInTheLog(t *testing.T) {
	c := newCommands(t)
	must(t, c.fetch())
	must(t, c.saveJobs())
	if got := c.roles(); !slices.Equal(got, []string{"Backend Engineer"}) {
		t.Errorf("got %q", got)
	}
}

func TestSavingJobsAgainAddsNothing(t *testing.T) {
	c := newCommands(t)
	must(t, c.fetch())
	must(t, c.saveJobs())
	must(t, c.saveJobs())
	if got := c.roles(); len(got) != 1 {
		t.Errorf("got %q, want the job once", got)
	}
}

func TestFetchFailsWhenNothingCanBeRead(t *testing.T) {
	c := newCommands(t)
	c.site.down = true
	if err := c.fetch(); err == nil {
		t.Error("nothing could be read, so fetch must say so")
	}
}

func TestAFailedFetchKeepsTheEarlierJobs(t *testing.T) {
	c := newCommands(t)
	must(t, c.fetch())
	c.site.down = true
	if err := c.fetch(); err == nil {
		t.Fatal("the site is down")
	}
	must(t, c.saveJobs())
	if got := c.roles(); len(got) != 1 {
		t.Errorf("got %q, want the job that was read before", got)
	}
}
