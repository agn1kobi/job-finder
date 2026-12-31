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
	"github.com/agn1kobi/job-finder/internal/testdb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func TestDataPage(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	web := newSite(pool, &fakeCollector{})
	web.app.Now = time.Now
	if page := send(web, "/data", nil); page.Code != http.StatusOK {
		t.Errorf("without data: got %d", page.Code)
	}

	broken := errors.New("<b>down</b>")
	if err := web.health.Record(ctx, health.Fetch, func() (health.Result, error) { return health.Result{Found: 1234, Failed: 56}, nil }); err != nil {
		t.Fatal(err)
	}
	if err := web.health.Record(ctx, health.Sync, func() (health.Result, error) { return health.Result{}, broken }); !errors.Is(err, broken) {
		t.Fatal(err)
	}
	example := testdb.AddCompany(t, web.pool, board.Board{Sponsor: vacancy.Sponsor{Name: "Example"}, Kind: "page", Slug: "https://example.com/jobs"})
	for _, jobs := range [][]vacancy.Job{{{Company: "Example", Role: "Developer"}}, nil} {
		if err := web.jobs.Save(ctx, []board.Result{{Board: example, Jobs: jobs}}); err != nil {
			t.Fatal(err)
		}
	}
	page := send(web, "/data", nil).Body.String()
	for _, want := range []string{
		`<td>Jobs: just updated</td><td class="number">1234</td><td class="number">56</td>`,
		`<td class="late">Email: never. The last try failed: &lt;b&gt;down&lt;/b&gt;`,
		`<a href="https://example.com/jobs" target="_blank" rel="noopener noreferrer">Example</a></td><td class="number">1</td><td class="long">no jobs on the page</td>`,
	} {
		if !strings.Contains(page, want) {
			t.Errorf("the page does not have %s\n%s", want, page)
		}
	}
}

func TestDataPageShowsUnmatchedEmails(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	web := newSite(pool, &fakeCollector{})
	add(t, web,
		&applog.Application{Company: "Example", Role: "Backend Developer", Stage: applog.Applied},
		&applog.Application{Company: "Example", Role: "Data Engineer", Stage: applog.Applied})
	_, err := pool.Exec(ctx, `INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw) VALUES
		('clear', '', '2026-12-01', '', 'jobs@example.com', 'Your application for Data Engineer', 'Thank you for applying.', '{}'),
		('vague', '', '2026-12-02', '', 'jobs@example.com', 'News', 'We regret to inform you about your application.', '{}'),
		('other', '', '2026-12-03', '', 'jobs@example.com', 'Our interview tips', 'Read them now.', '{}')`)
	if err != nil {
		t.Fatal(err)
	}
	linkEmails(t, web, pool)
	page := send(web, "/data", nil).Body.String()
	if !strings.Contains(page, "could not be matched? (1)") || !strings.Contains(page, `#all/vague" target="_blank" rel="noopener noreferrer">News</a></td><td>rejected</td>`) {
		t.Errorf("want only the vague one, because it does not name a role:\n%s", page)
	}
	if got := load(t, web); got.Applications[0].Stage != applog.Applied || got.Applications[1].Stage != applog.Applied {
		t.Error("looking at the page must not change the applications")
	}
}

func TestDataPageShowsCompanyNotes(t *testing.T) {
	web := newSite(testdb.New(t), &fakeCollector{})
	_, err := web.pool.Exec(context.Background(), "INSERT INTO companies (name, kvk, avoid, note) VALUES ('Example', '', true, 'needs Dutch')")
	if err != nil {
		t.Fatal(err)
	}
	if page := send(web, "/data", nil).Body.String(); !strings.Contains(page, `<td>Example</td><td class="long">needs Dutch</td><td>never suggested</td>`) {
		t.Errorf("the note is missing:\n%s", page)
	}
}
