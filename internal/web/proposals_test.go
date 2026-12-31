package web

import (
	"context"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/mail"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

// linkEmails does what the sync command does after a download.
func linkEmails(t *testing.T, web *Server, pool *pgxpool.Pool) {
	t.Helper()
	emails, err := inbox.NewStore(pool).AboutApplications(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := web.log.LinkEmails(context.Background(), mail.ReadUpdates(emails)); err != nil {
		t.Fatal(err)
	}
}

// webWithProposals has one application with an interview and then a
// rejection, and a confirmation for an application that is not in the log.
func webWithProposals(t *testing.T) *Server {
	t.Helper()
	pool := testdb.New(t)
	web := New(applog.NewStore(pool), search.NewStore(pool), joblist.NewStore(pool), health.NewStore(pool))
	add(t, web, &applog.Application{Company: "Example", Role: "Data Engineer", Status: "applied", DateApplied: "2026-12-01", Result: "waiting"})
	_, err := pool.Exec(context.Background(), `INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw) VALUES
		('invite', '', '2026-12-05', '', 'jobs@example.com', 'Your application for Data Engineer', 'We invite you to an interview. <b>Hi</b>', '{}'),
		('no', '', '2026-12-09', '', 'jobs@example.com', 'Your application for Data Engineer', 'We regret to inform you.', '{}'),
		('new', '', '2026-12-10', '', 'jobs@other.example', 'Your application for Software Tester', 'Thank you for applying.', '{}')`)
	if err != nil {
		t.Fatal(err)
	}
	linkEmails(t, web, pool)
	return web
}

func TestNothingChangesWithoutAClick(t *testing.T) {
	web := webWithProposals(t)
	if page := send(web, "/", nil).Body.String(); !strings.Contains(page, "2 proposed changes") {
		t.Errorf("the first page does not say that there are 2:\n%s", page)
	}
	page := send(web, "/proposals", nil).Body.String()
	for _, want := range []string{"waiting → <strong>rejected</strong>", "We regret to inform you.", "&lt;b&gt;Hi&lt;/b&gt;", "not in your list yet: waiting", `name="email" value="invite"`} {
		if !strings.Contains(page, want) {
			t.Errorf("the page does not have %q:\n%s", want, page)
		}
	}
	if log := load(t, web); len(log.Applications) != 1 || log.Applications[0].Result != "waiting" {
		t.Error("looking at the proposals changed the applications")
	}
}

func TestAcceptAndReject(t *testing.T) {
	tests := []struct {
		name     string
		decision string
		emails   []string
		want     string // the results of all applications after it
		left     string // what the first page still says
	}{
		{"accept", "accept", []string{"invite", "no"}, "rejected", "1 proposed change "},
		{"accept only what you saw", "accept", []string{"invite"}, "interviewing", "2 proposed changes "},
		{"accept a new application", "accept", []string{"new"}, "waiting waiting", "1 proposed change "},
		{"reject", "reject", []string{"invite", "no"}, "waiting", "1 proposed change "},
		{"reject the last email only", "reject", []string{"no"}, "waiting", "2 proposed changes "},
		{"unknown email", "accept", []string{"x"}, "waiting", "Not done: "},
		{"no decision", "", []string{"no"}, "waiting", "Not done: "},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			web := webWithProposals(t)
			answer := send(web, "/proposals", url.Values{"decision": {tt.decision}, "email": tt.emails, "back": {"/proposals"}})
			if got := answer.Header().Get("Location"); got != "/proposals" {
				t.Errorf("went to %q", got)
			}
			var results []string
			for _, app := range load(t, web).Applications {
				results = append(results, app.Result)
			}
			if got := strings.Join(results, " "); got != tt.want {
				t.Errorf("results are %q, want %q", got, tt.want)
			}
			if page := send(web, "/", nil).Body.String(); !strings.Contains(page, tt.left) {
				t.Errorf("the page does not have %q:\n%s", tt.left, page)
			}
		})
	}
}

func TestAnAcceptedApplicationShowsItsEmail(t *testing.T) {
	web := webWithProposals(t)
	send(web, "/proposals", url.Values{"decision": {"accept"}, "email": {"new"}})
	if page := send(web, "/application?id=2", nil).Body.String(); !strings.Contains(page, "#all/new") {
		t.Errorf("the email is not in the history of the new application:\n%s", page)
	}
}
