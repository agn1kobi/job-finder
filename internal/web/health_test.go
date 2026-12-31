package web

import (
	"context"
	"errors"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/testdb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func TestHealthPage(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	web := New(applog.NewStore(pool), search.NewStore(pool), joblist.NewStore(pool), inbox.NewStore(pool), health.NewStore(pool))
	web.now = time.Now
	if page := send(web, "/health", nil); page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "Nothing measured yet") {
		t.Errorf("without data: got %d", page.Code)
	}

	if _, err := pool.Exec(ctx, "INSERT INTO measurements (name, percent, commit) VALUES ('coverage', 70, 'a'), ('coverage', 81.4, 'b')"); err != nil {
		t.Fatal(err)
	}
	broken := errors.New("<b>down</b>")
	if err := web.health.Record(ctx, health.Fetch, func() (health.Result, error) { return health.Result{Found: 1234, Failed: 56}, nil }); err != nil {
		t.Fatal(err)
	}
	if err := web.health.Record(ctx, health.Sync, func() (health.Result, error) { return health.Result{}, broken }); !errors.Is(err, broken) {
		t.Fatal(err)
	}
	example := board.Board{Sponsor: vacancy.Sponsor{Name: "Example"}, Kind: "page", Slug: "https://example.com/jobs"}
	for _, jobs := range [][]vacancy.Job{{{Company: "Example", Role: "Developer"}}, nil} { // one job, and then none
		if err := web.jobs.Save(ctx, []board.Result{{Board: example, Jobs: jobs}}); err != nil {
			t.Fatal(err)
		}
	}
	page := send(web, "/health", nil).Body.String()
	for _, want := range []string{
		`<td>Jobs: just updated</td><td class="number">1234</td><td class="number">56</td>`,
		`<td class="late">Email: never. The last try failed: &lt;b&gt;down&lt;/b&gt;`, // an error can hold text from a website
		`<a href="https://example.com/jobs" target="_blank" rel="noopener noreferrer">Example</a></td><td class="number">1</td><td class="long">no jobs on the page</td>`,
		`<td class="number">81%</td><td class="number">70%</td><td>just updated, version b</td>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page does not have %s\n%s", want, page)
		}
	}
}

func TestHealthPageShowsUnmatchedEmails(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	web := New(applog.NewStore(pool), search.NewStore(pool), joblist.NewStore(pool), inbox.NewStore(pool), health.NewStore(pool))
	add(t, web,
		&applog.Application{Company: "Example", Role: "Backend Developer", Status: "applied"},
		&applog.Application{Company: "Example", Role: "Data Engineer", Status: "applied"})
	_, err := pool.Exec(ctx, `INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw) VALUES
		('clear', '', '2026-12-01', '', 'jobs@example.com', 'Your application for Data Engineer', 'Thank you for applying.', '{}'),
		('vague', '', '2026-12-02', '', 'jobs@example.com', 'News', 'We regret to inform you about your application.', '{}'),
		('other', '', '2026-12-03', '', 'jobs@example.com', 'Our interview tips', 'Read them now.', '{}')`)
	if err != nil {
		t.Fatal(err)
	}
	page := send(web, "/health", nil).Body.String()
	if !strings.Contains(page, "could not be matched? (1)") || !strings.Contains(page, `#all/vague" target="_blank" rel="noopener noreferrer">News</a></td><td>rejected</td>`) {
		t.Errorf("want only the vague one, because it does not name a role:\n%s", page)
	}
	if got := load(t, web); got.Applications[0].Result != "" || got.Applications[1].Result != "" {
		t.Error("looking at the page must not change the applications")
	}
}
