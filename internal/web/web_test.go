package web

import (
	"compress/gzip"
	"context"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/app"
	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/mail"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

type testSite struct {
	*Server
	log    *applog.Store
	jobs   *joblist.Store
	health *health.Store
}

func newSite(pool *pgxpool.Pool, collector app.Collector) *testSite {
	return &testSite{New(app.New(pool, collector)), applog.NewStore(pool), joblist.NewStore(pool), health.NewStore(pool)}
}

func testWeb(t *testing.T) *testSite {
	t.Helper()
	return webWithCollector(t, &fakeCollector{})
}

func webWithCollector(t *testing.T, collector *fakeCollector) *testSite {
	t.Helper()
	web := newSite(testdb.New(t), collector)
	web.app.Now = func() time.Time { return time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC) }
	add(t, web,
		&applog.Application{Company: "Alpha", Role: "Developer", KvK: "11111111", Status: "to apply", Note: "https://example.com/1"},
		&applog.Application{Company: "Beta", Role: "Tester", Status: "applied", DateApplied: "2026-11-01", Result: "waiting"},
		&applog.Application{Company: "Gamma", Role: "PLC Engineer", Status: "applied", DateApplied: "2026-12-20", Result: "waiting"},
		&applog.Application{Company: "Delta", Role: "Developer", Status: "applied", DateApplied: "2026-12-01", Result: "rejected", ResultDate: "2026-12-10"},
		&applog.Application{Company: "Closed Company", Status: "exclude"},
	)
	return web
}

func add(t *testing.T, web *testSite, apps ...*applog.Application) {
	t.Helper()
	err := web.log.Update(context.Background(), func(log *applog.Log) error {
		log.Applications = append(log.Applications, apps...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

func send(web *testSite, path string, form url.Values, headers ...string) *httptest.ResponseRecorder {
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

func load(t *testing.T, web *testSite) *applog.Log {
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

func companiesOn(page string) string {
	var companies []string
	for line := range strings.Lines(page) {
		if name, found := strings.CutPrefix(strings.TrimSpace(line), `<td class="company">`); found {
			companies = append(companies, strings.TrimSuffix(name, "</td>"))
		}
	}
	return strings.Join(companies, ",")
}

func TestPageFiltersAndSorts(t *testing.T) {
	web := testWeb(t)
	for _, tt := range []struct{ name, path, want string }{
		{"newest application first, no date last", "/", "Gamma,Delta,Beta,Alpha,Closed Company"},
		{"by company", "/?sort=company", "Alpha,Beta,Closed Company,Delta,Gamma"},
		{"longest wait first", "/?sort=-days&show=waiting", "Beta,Gamma"},
		{"no answer for a long time", "/?show=no+answer+in+30+days", "Beta"},
		{"closed", "/?show=closed", "Delta"},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := companiesOn(send(web, tt.path, nil).Body.String()); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestPageLinksToTheJob(t *testing.T) {
	if page := send(testWeb(t), "/", nil).Body.String(); !strings.Contains(page, `<a href="https://example.com/1"`) {
		t.Error("the job has no link")
	}
}

func TestMarkGoesBackToTheSameTab(t *testing.T) {
	answer := send(testWeb(t), "/mark", idForm("1", "action", "Applied", "back", "/?show=to+apply"))
	if answer.Code != http.StatusSeeOther || answer.Header().Get("Location") != "/?show=to+apply" {
		t.Errorf("got %d to %q", answer.Code, answer.Header().Get("Location"))
	}
}

func TestMarkAsApplied(t *testing.T) {
	web := testWeb(t)
	send(web, "/mark", idForm("1", "action", "Applied"))
	if row := find(t, load(t, web), 1); row.Status != "applied" || row.DateApplied != "2026-12-30" || row.Result != "waiting" {
		t.Errorf("Alpha = %+v", row)
	}
}

func webWithARejection(t *testing.T) *testSite {
	t.Helper()
	web := testWeb(t)
	send(web, "/mark", idForm("2", "action", "Rejected"))
	return web
}

func TestMarkAsRejected(t *testing.T) {
	row := find(t, load(t, webWithARejection(t)), 2)
	if row.Result != "rejected" || row.ResultDate != "2026-12-30" || row.DateApplied != "2026-11-01" {
		t.Errorf("Beta = %+v", row)
	}
}

func TestAnOlderEmailDoesNotUndoAClick(t *testing.T) {
	if got := resultAfterInvitation(t, webWithARejection(t), time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)); got != "rejected" {
		t.Errorf("got %q", got)
	}
}

func TestALateInvitationStillCounts(t *testing.T) {
	if got := resultAfterInvitation(t, webWithARejection(t), time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)); got != "interviewing" {
		t.Errorf("got %q", got)
	}
}

func resultAfterInvitation(t *testing.T, web *testSite, date time.Time) string {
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
	web := newSite(pool, &fakeCollector{})
	add(t, web, &applog.Application{Company: "Delta", Status: "applied", Result: "rejected"})

	send(web, "/flag", idForm("1", "note", " this was a confirmation "))
	send(web, "/mark", idForm("1", "action", string(applog.MarkInterview)))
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

func TestPageWarnsWhenTheWebsiteIsAGuess(t *testing.T) {
	pool := testdb.New(t)
	web := newSite(pool, &fakeCollector{})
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
	web.app.Now = time.Now
	err := web.health.Record(context.Background(), health.Fetch, func() (health.Result, error) { return health.Result{Found: 1}, nil })
	if err != nil {
		t.Fatal(err)
	}
	page := send(web, "/", nil).Body.String()
	if !strings.Contains(page, "<span>Jobs: just updated</span>") || !strings.Contains(page, `<span class="late">Email: never`) {
		t.Error("the page must say that the jobs are fresh and the email is not")
	}
}

func webWithManyRows(t *testing.T) *testSite {
	t.Helper()
	web := newSite(testdb.New(t), &fakeCollector{})
	var apps []*applog.Application
	for range firstRows + 1 {
		apps = append(apps, &applog.Application{Company: "Example", Status: "to apply"})
	}
	add(t, web, apps...)
	return web
}

func TestPageStartsWithTheFirstRows(t *testing.T) {
	page := send(webWithManyRows(t), "/", nil).Body.String()
	if got := strings.Count(page, `<td class="company">`); got != firstRows {
		t.Errorf("got %d rows, want %d", got, firstRows)
	}
}

func TestPageLinksToAllRows(t *testing.T) {
	page := send(webWithManyRows(t), "/", nil).Body.String()
	if !strings.Contains(page, `<a href="/?show=all&amp;sort=-applied&amp;rows=all">Show all 51</a>`) {
		t.Error("the other rows cannot be reached")
	}
}

func TestPageShowsAllRows(t *testing.T) {
	page := send(webWithManyRows(t), "/?rows=all", nil).Body.String()
	if got := strings.Count(page, `<td class="company">`); got != firstRows+1 {
		t.Errorf("got %d rows, want %d", got, firstRows+1)
	}
}

func TestPageIsCompressed(t *testing.T) {
	web := testWeb(t)
	small, err := gzip.NewReader(send(web, "/", nil, "Accept-Encoding", "gzip").Body)
	if err != nil {
		t.Fatal(err)
	}
	page, err := io.ReadAll(small)
	if err != nil || string(page) != send(web, "/", nil).Body.String() {
		t.Errorf("the compressed page is not the same: %v", err)
	}
}
