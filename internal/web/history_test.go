package web

import (
	"context"
	"net/http"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func TestHistoryShowsTheEmailsOfOneApplication(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	web := newSite(pool, &fakeCollector{})
	add(t, web,
		&applog.Application{Company: "Example", Role: "Data Engineer", Stage: applog.Applied},
		&applog.Application{Company: "Other", Role: "Tester", Stage: applog.Applied})
	_, err := pool.Exec(ctx, `INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw) VALUES
		('first', '', '2026-12-01', '', 'jobs@example.com', 'Your application for Data Engineer', 'Thank you for applying.', '{}')`)
	if err != nil {
		t.Fatal(err)
	}
	linkEmails(t, web, pool)
	example, other := "/application?id="+idAt(t, web, "Example"), "/application?id="+idAt(t, web, "Other")

	if page := send(web, "/", nil).Body.String(); !strings.Contains(page, `<a href="`+example+`">1 email</a>`) || strings.Contains(page, other) {
		t.Errorf("want a link to the emails of the first application only:\n%s", page)
	}
	page := send(web, example, nil).Body.String()
	if !strings.Contains(page, "#all/first") || !strings.Contains(page, "<td>waiting</td>") {
		t.Errorf("the email is not in the history:\n%s", page)
	}
	if page := send(web, other, nil).Body.String(); strings.Contains(page, "#all/first") {
		t.Error("the email of another application is in the history")
	}
	for _, path := range []string{"/application?id=99", "/application?id=x", "/application"} {
		if got := send(web, path, nil).Code; got != http.StatusNotFound {
			t.Errorf("%s: got %d, want 404", path, got)
		}
	}
}
