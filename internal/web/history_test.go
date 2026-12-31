package web

import (
	"context"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/mail"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func TestHistoryShowsTheEmailsOfOneApplication(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	web := New(applog.NewStore(pool), search.NewStore(pool), joblist.NewStore(pool), inbox.NewStore(pool), health.NewStore(pool))
	add(t, web,
		&applog.Application{Company: "Example", Role: "Data Engineer", Status: "applied"},
		&applog.Application{Company: "Other", Role: "Tester", Status: "applied"})
	_, err := pool.Exec(ctx, `INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw) VALUES
		('first', '', '2026-12-01', '', 'jobs@example.com', 'Your application for Data Engineer', 'Thank you for applying.', '{}')`)
	if err != nil {
		t.Fatal(err)
	}
	emails, err := web.emails.AboutApplications(ctx, time.Time{})
	if err != nil {
		t.Fatal(err)
	}
	if err := web.log.LinkEmails(ctx, mail.ReadUpdates(emails)); err != nil {
		t.Fatal(err)
	}

	if page := send(web, "/", nil).Body.String(); !strings.Contains(page, `<a href="/application?id=1">1 email</a>`) || strings.Contains(page, "/application?id=2") {
		t.Errorf("want a link to the emails of the first application only:\n%s", page)
	}
	page := send(web, "/application?id=1", nil).Body.String()
	if !strings.Contains(page, "#all/first") || !strings.Contains(page, "<td>waiting</td>") {
		t.Errorf("the email is not in the history:\n%s", page)
	}
	if page := send(web, "/application?id=2", nil).Body.String(); strings.Contains(page, "#all/first") {
		t.Error("the email of another application is in the history")
	}
	for _, path := range []string{"/application?id=99", "/application?id=x", "/application"} {
		if got := send(web, path, nil).Code; got != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", path, got)
		}
	}
}
