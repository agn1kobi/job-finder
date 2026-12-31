package web

import (
	"context"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/mail"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func linkEmails(t *testing.T, web *testSite, pool *pgxpool.Pool) {
	t.Helper()
	emails, err := inbox.NewStore(pool).AboutApplications(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if err := web.log.LinkEmails(context.Background(), mail.ReadUpdates(emails)); err != nil {
		t.Fatal(err)
	}
}

func webWithProposals(t *testing.T) *testSite {
	t.Helper()
	pool := testdb.New(t)
	web := newSite(pool, &fakeCollector{})
	add(t, web, &applog.Application{Company: "Example", Role: "Data Engineer", Stage: applog.Applied, DateApplied: "2026-12-01"})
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

func TestFirstPageCountsTheProposals(t *testing.T) {
	if page := send(webWithProposals(t), "/", nil).Body.String(); !strings.Contains(page, "2 proposed changes") {
		t.Errorf("the first page does not say that there are 2:\n%s", page)
	}
}

func TestProposalsPageShows(t *testing.T) {
	page := send(webWithProposals(t), "/proposals", nil).Body.String()
	for name, want := range map[string]string{
		"the change":                   "applied → <strong>rejected</strong>",
		"the text of the email":        "We regret to inform you.",
		"HTML in an email as text":     "&lt;b&gt;Hi&lt;/b&gt;",
		"a new application":            "not in your list yet: applied",
		"which emails a click accepts": `name="email" value="invite"`,
	} {
		t.Run(name, func(t *testing.T) {
			if !strings.Contains(page, want) {
				t.Errorf("the page does not have %q:\n%s", want, page)
			}
		})
	}
}

func TestLookingAtTheProposalsChangesNothing(t *testing.T) {
	web := webWithProposals(t)
	send(web, "/proposals", nil)
	if got := resultsOf(t, web); got != "applied" {
		t.Errorf("results are %q", got)
	}
}

func decide(web *testSite, decision string, emails ...string) *httptest.ResponseRecorder {
	return send(web, "/proposals", url.Values{"decision": {decision}, "email": emails, "back": {"/proposals"}})
}

func resultsOf(t *testing.T, web *testSite) string {
	t.Helper()
	var results []string
	for _, app := range load(t, web).Applications {
		results = append(results, string(app.Stage))
	}
	return strings.Join(results, " ")
}

var decisions = []struct {
	name     string
	decision string
	emails   []string
	results  string
	message  string
}{
	{"accept", "accept", []string{"invite", "no"}, "rejected", "1 proposed change "},
	{"accept only what you saw", "accept", []string{"invite"}, "in progress", "2 proposed changes "},
	{"accept a new application", "accept", []string{"new"}, "applied applied", "1 proposed change "},
	{"reject", "reject", []string{"invite", "no"}, "applied", "1 proposed change "},
	{"reject the last email only", "reject", []string{"no"}, "applied", "2 proposed changes "},
	{"unknown email", "accept", []string{"x"}, "applied", "Not done: "},
	{"no decision", "", []string{"no"}, "applied", "Not done: "},
}

func TestADecisionSetsTheResult(t *testing.T) {
	for _, tt := range decisions {
		t.Run(tt.name, func(t *testing.T) {
			web := webWithProposals(t)
			decide(web, tt.decision, tt.emails...)
			if got := resultsOf(t, web); got != tt.results {
				t.Errorf("results are %q, want %q", got, tt.results)
			}
		})
	}
}

func TestAfterADecisionThePageSaysWhatIsLeft(t *testing.T) {
	for _, tt := range decisions {
		t.Run(tt.name, func(t *testing.T) {
			web := webWithProposals(t)
			decide(web, tt.decision, tt.emails...)
			if page := send(web, "/", nil).Body.String(); !strings.Contains(page, tt.message) {
				t.Errorf("the page does not have %q:\n%s", tt.message, page)
			}
		})
	}
}

func TestADecisionGoesBackToTheProposals(t *testing.T) {
	if got := decide(webWithProposals(t), "accept", "no").Header().Get("Location"); got != "/proposals" {
		t.Errorf("went to %q", got)
	}
}

func TestAnAcceptedApplicationShowsItsEmail(t *testing.T) {
	web := webWithProposals(t)
	send(web, "/proposals", url.Values{"decision": {"accept"}, "email": {"new"}})
	if page := send(web, "/application?id="+idAt(t, web, "other"), nil).Body.String(); !strings.Contains(page, "#all/new") {
		t.Errorf("the email is not in the history of the new application:\n%s", page)
	}
}
