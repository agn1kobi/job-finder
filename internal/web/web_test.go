package web

import (
	"context"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/inbox"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/mail"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/testdb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func testWeb(t *testing.T) *Server {
	t.Helper()
	pool := testdb.New(t)
	web := New(applog.NewStore(pool), search.NewStore(pool), joblist.NewStore(pool), inbox.NewStore(pool), health.NewStore(pool))
	web.now = func() time.Time { return time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC) }
	add(t, web,
		&applog.Application{Company: "Alpha", Role: "Developer", KvK: "11111111", Status: "to apply", Note: "https://example.com/1"},
		&applog.Application{Company: "Beta", Role: "Tester", Status: "applied", DateApplied: "2026-11-01", Result: "waiting"},
		&applog.Application{Company: "Gamma", Role: "PLC Engineer", Status: "applied", DateApplied: "2026-12-20", Result: "waiting"},
		&applog.Application{Company: "Delta", Role: "Developer", Status: "applied", DateApplied: "2026-12-01", Result: "rejected", ResultDate: "2026-12-10"},
		&applog.Application{Company: "Closed Company", Status: "exclude"},
	)
	return web
}

// add stores applications. In a new database they get the ids 1, 2, 3 and so on.
func add(t *testing.T, web *Server, apps ...*applog.Application) {
	t.Helper()
	err := web.log.Update(context.Background(), func(log *applog.Log) error {
		log.Applications = append(log.Applications, apps...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// send calls the page like a browser does. A nil form means: open the page.
func send(web *Server, path string, form url.Values, headers ...string) *httptest.ResponseRecorder {
	method := http.MethodPost
	if form == nil {
		method = http.MethodGet
	}
	request := httptest.NewRequest(method, "http://localhost:8080"+path, strings.NewReader(form.Encode()))
	request.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	for i := 0; i < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}
	answer := httptest.NewRecorder()
	web.Handler().ServeHTTP(answer, request)
	return answer
}

func idForm(id string, more ...string) url.Values {
	form := url.Values{"id": {id}}
	for i := 0; i < len(more); i += 2 {
		form.Set(more[i], more[i+1])
	}
	return form
}

func load(t *testing.T, web *Server) *applog.Log {
	t.Helper()
	log, err := web.log.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return log
}

func find(t *testing.T, log *applog.Log, id int64) *applog.Application {
	t.Helper()
	app, err := log.Find(id)
	if err != nil {
		t.Fatal(err)
	}
	return app
}

func TestPageFiltersAndSorts(t *testing.T) {
	tests := []struct {
		name, path string
		want       []string // companies, in this order
	}{
		{"newest application first, no date last", "/", []string{"Gamma", "Delta", "Beta", "Alpha", "Closed Company"}},
		{"by company", "/?sort=company", []string{"Alpha", "Beta", "Closed Company", "Delta", "Gamma"}},
		{"longest wait first", "/?sort=-days&show=waiting", []string{"Beta", "Gamma"}},
		{"no answer for a long time", "/?show=no+answer+in+30+days", []string{"Beta"}},
		{"closed", "/?show=closed", []string{"Delta"}},
	}
	web := testWeb(t)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			page := send(web, tt.path, nil).Body.String()
			var got []string
			for _, line := range strings.Split(page, "\n") {
				if name, found := strings.CutPrefix(strings.TrimSpace(line), `<td class="company">`); found {
					got = append(got, strings.TrimSuffix(name, "</td>"))
				}
			}
			if strings.Join(got, ",") != strings.Join(tt.want, ",") {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
	if page := send(web, "/", nil).Body.String(); !strings.Contains(page, `<a href="https://example.com/1"`) {
		t.Error("the job has no link")
	}
}

func TestMarkFromThePage(t *testing.T) {
	web := testWeb(t)
	answer := send(web, "/mark", idForm("1", "action", "Applied", "back", "/?show=to+apply"))
	if answer.Code != http.StatusSeeOther || answer.Header().Get("Location") != "/?show=to+apply" {
		t.Errorf("got %d to %q", answer.Code, answer.Header().Get("Location"))
	}
	if row := find(t, load(t, web), 1); row.Status != "applied" || row.DateApplied != "2026-12-30" || row.Result != "waiting" {
		t.Errorf("Alpha = %+v", row)
	}

	send(web, "/mark", idForm("2", "action", "Rejected"))
	row := find(t, load(t, web), 2)
	if row.Result != "rejected" || row.ResultDate != "2026-12-30" || row.DateApplied != "2026-11-01" {
		t.Errorf("Beta = %+v", row)
	}
	if got := resultAfterInvitation(t, web, time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)); got != "rejected" {
		t.Errorf("an older email must not undo a click: got %q", got)
	}
	if got := resultAfterInvitation(t, web, time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)); got != "interviewing" {
		t.Errorf("a late invitation must still count: got %q", got)
	}
}

// resultAfterInvitation is Beta's result after an email with an invitation.
func resultAfterInvitation(t *testing.T, web *Server, date time.Time) string {
	t.Helper()
	log := load(t, web)
	log.Apply([]mail.Update{{Company: "Beta", Role: "Tester", Result: mail.Interview, Email: mail.Email{Date: date}}})
	return find(t, log, 2).Result
}

func TestMarkRefuses(t *testing.T) {
	tests := []struct {
		name string
		form url.Values
	}{
		{"no number", idForm("x", "action", "Rejected")},
		{"a row that does not exist", idForm("99", "action", "Applied")},
		{"an action that does not fit", idForm("5", "action", "Applied")},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			web := testWeb(t)
			before := load(t, web)
			send(web, "/mark", tt.form)
			if !reflect.DeepEqual(load(t, web), before) {
				t.Error("the log changed")
			}
			if page := send(web, "/", nil).Body.String(); !strings.Contains(page, "Not done:") {
				t.Error("the page does not say that it failed")
			}
		})
	}
}

func TestOtherWebsitesAreRefused(t *testing.T) {
	web := testWeb(t)
	form := idForm("1", "action", "Applied")
	if got := send(web, "/mark", form, "Sec-Fetch-Site", "cross-site").Code; got != http.StatusForbidden {
		t.Errorf("a form on another website: got %d", got)
	}
	request := httptest.NewRequest(http.MethodGet, "http://evil.example:8080/", nil)
	answer := httptest.NewRecorder()
	web.Handler().ServeHTTP(answer, request)
	if answer.Code != http.StatusForbidden {
		t.Errorf("another name for this computer: got %d", answer.Code)
	}
}

func TestFlag(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	web := New(applog.NewStore(pool), search.NewStore(pool), joblist.NewStore(pool), inbox.NewStore(pool), health.NewStore(pool))
	add(t, web, &applog.Application{Company: "Delta", Status: "applied", Result: "rejected"})

	send(web, "/flag", idForm("1", "note", " this was a confirmation "))
	send(web, "/mark", idForm("1", "action", string(applog.MarkInterview))) // the flag keeps the old result
	for _, wrong := range []url.Values{idForm("1", "note", " "), idForm("99", "note", "who?")} {
		send(web, "/flag", wrong)
		if page := send(web, "/", nil).Body.String(); !strings.Contains(page, "Not done:") {
			t.Errorf("%v: the page does not say that it failed", wrong)
		}
	}
	var got string
	err := pool.QueryRow(ctx, "SELECT string_agg(concat_ws(', ', application_id, status, result, problem), '; ') FROM flags").Scan(&got)
	if want := "1, applied, rejected, this was a confirmation"; err != nil || got != want {
		t.Errorf("got %q and %v, want %q", got, err, want)
	}
}

func TestFindAddsNewJobsOnce(t *testing.T) {
	web := testWeb(t)
	job := vacancy.Job{Company: "New Company", KvK: "1", Role: "Backend Engineer", Location: "Utrecht", URL: "https://example.com/2"}
	if err := web.jobs.Save(context.Background(), []board.Result{{Jobs: []vacancy.Job{job}}}); err != nil {
		t.Fatal(err)
	}
	send(web, "/find", url.Values{})
	send(web, "/find", url.Values{})
	log := load(t, web)
	if len(log.Applications) != 6 {
		t.Fatalf("got %d applications, want 6", len(log.Applications))
	}
	if row := log.Applications[5]; row.Company != "New Company" || applog.GroupOf(row) != applog.ToApply {
		t.Errorf("new application = %+v", row)
	}
}

func TestPageWarnsWhenTheWebsiteIsAGuess(t *testing.T) {
	pool := testdb.New(t)
	web := New(applog.NewStore(pool), search.NewStore(pool), joblist.NewStore(pool), inbox.NewStore(pool), health.NewStore(pool))
	add(t, web,
		&applog.Application{Company: "Alpha", KvK: "11111111", Status: "to apply"},
		&applog.Application{Company: "Beta", KvK: "22222222", Status: "to apply"})
	_, err := pool.Exec(context.Background(), `INSERT INTO companies (name, kvk, website, proof) VALUES
		('Alpha', '11111111', 'https://alpha.example', 'name'), ('Beta', '22222222', 'https://beta.example', 'kvk')`)
	if err != nil {
		t.Fatal(err)
	}
	page := send(web, "/", nil).Body.String()
	if !strings.Contains(page, "https://alpha.example") || strings.Contains(page, "https://beta.example") {
		t.Error("only Alpha needs a check: Beta shows its KvK number")
	}
}

func TestPageSaysHowOldTheDataIs(t *testing.T) {
	web := testWeb(t)
	web.now = time.Now // the runs have the real time
	err := web.health.Record(context.Background(), health.Fetch, func() (health.Result, error) { return health.Result{Found: 1}, nil })
	if err != nil {
		t.Fatal(err)
	}
	page := send(web, "/", nil).Body.String()
	if !strings.Contains(page, "<span>Jobs: just updated</span>") || !strings.Contains(page, `<span class="late">Email: never`) {
		t.Error("the page must say that the jobs are fresh and the email is not")
	}
}
