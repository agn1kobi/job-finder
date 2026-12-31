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
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/mail"
	"github.com/agn1kobi/job-finder/internal/testdb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

type testSite struct {
	*Server
	log    *applog.Store
	jobs   *joblist.Store
	pool   *pgxpool.Pool
	health *health.Store
}

func newSite(pool *pgxpool.Pool, collector app.Collector) *testSite {
	return &testSite{New(app.New(pool, collector)), applog.NewStore(pool), joblist.NewStore(pool), pool, health.NewStore(pool)}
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
		&applog.Application{Company: "Alpha", Role: "Developer", Stage: applog.ToApply, Note: "https://example.com/1"},
		&applog.Application{Company: "Beta", Role: "Tester", Stage: applog.Applied, DateApplied: "2026-11-01"},
		&applog.Application{Company: "Gamma", Role: "PLC Engineer", Stage: applog.Applied, DateApplied: "2026-12-20"},
		&applog.Application{Company: "Delta", Role: "Developer", Stage: applog.Rejected, StageAt: "2026-12-10T00:00:00Z", DateApplied: "2026-12-01"},
		&applog.Application{Company: "Skipped Company", Stage: applog.Skipped},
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

func find(t *testing.T, log *applog.Log, company string) *applog.Application {
	t.Helper()
	for _, app := range log.Applications {
		if app.Company == company {
			return app
		}
	}
	t.Fatalf("no application at %s", company)
	return nil
}

func idAt(t *testing.T, web *testSite, company string) string {
	t.Helper()
	return find(t, load(t, web), company).ID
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
		{"newest application first, no date last", "/", "Gamma,Delta,Beta,Alpha,Skipped Company"},
		{"by company", "/?sort=company", "Alpha,Beta,Delta,Gamma,Skipped Company"},
		{"longest wait first", "/?sort=-days&show=applied", "Beta,Gamma"},
		{"no answer for a long time", "/?show=no+answer+in+30+days", "Beta"},
		{"rejected", "/?show=rejected", "Delta"},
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
	web := testWeb(t)
	answer := send(web, "/mark", idForm(idAt(t, web, "Alpha"), "stage", "applied", "back", "/?show=to+apply"))
	if answer.Code != http.StatusSeeOther || answer.Header().Get("Location") != "/?show=to+apply" {
		t.Errorf("got %d to %q", answer.Code, answer.Header().Get("Location"))
	}
}

func TestMarkAsApplied(t *testing.T) {
	web := testWeb(t)
	send(web, "/mark", idForm(idAt(t, web, "Alpha"), "stage", "applied"))
	if row := find(t, load(t, web), "Alpha"); row.Stage != applog.Applied || row.DateApplied != "2026-12-30" {
		t.Errorf("Alpha = %+v", row)
	}
}

func webWithARejection(t *testing.T) *testSite {
	t.Helper()
	web := testWeb(t)
	send(web, "/mark", idForm(idAt(t, web, "Beta"), "stage", "rejected"))
	return web
}

func TestMarkAsRejected(t *testing.T) {
	row := find(t, load(t, webWithARejection(t)), "Beta")
	if row.Stage != applog.Rejected || row.StageAt != "2026-12-30T12:00:00Z" || row.DateApplied != "2026-11-01" {
		t.Errorf("Beta = %+v", row)
	}
}

func TestAnOlderEmailDoesNotUndoAClick(t *testing.T) {
	if got := stageAfterInvitation(t, webWithARejection(t), time.Date(2026, 12, 29, 12, 0, 0, 0, time.UTC)); got != applog.Rejected {
		t.Errorf("got %q", got)
	}
}

func TestALateInvitationStillCounts(t *testing.T) {
	if got := stageAfterInvitation(t, webWithARejection(t), time.Date(2027, 1, 5, 12, 0, 0, 0, time.UTC)); got != applog.InProgress {
		t.Errorf("got %q", got)
	}
}

func stageAfterInvitation(t *testing.T, web *testSite, date time.Time) applog.Stage {
	t.Helper()
	log := load(t, web)
	log.Apply([]mail.Update{{Company: "Beta", Role: "Tester", Result: mail.Interview, Email: mail.Email{Date: date}}})
	return find(t, log, "Beta").Stage
}

func TestMarkRefuses(t *testing.T) {
	tests := []struct {
		name    string
		company string
		stage   string
	}{
		{"an application that does not exist", "", "applied"},
		{"a stage that does not fit", "Skipped Company", "applied"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			web := testWeb(t)
			before := load(t, web)
			id := "no id"
			if tt.company != "" {
				id = idAt(t, web, tt.company)
			}
			send(web, "/mark", idForm(id, "stage", tt.stage))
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
	form := idForm(idAt(t, web, "Alpha"), "stage", "applied")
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

func TestPageWarnsWhenTheWebsiteIsAGuess(t *testing.T) {
	web := newSite(testdb.New(t), &fakeCollector{})
	alpha := testdb.AddCompany(t, web.pool, board.Board{Sponsor: vacancy.Sponsor{Name: "Alpha"}})
	beta := testdb.AddCompany(t, web.pool, board.Board{Sponsor: vacancy.Sponsor{Name: "Beta"}})
	_, err := web.pool.Exec(context.Background(), `UPDATE companies
		SET website = 'https://' || lower(name) || '.example', proof = CASE name WHEN 'Alpha' THEN 'name' ELSE 'kvk' END`)
	if err != nil {
		t.Fatal(err)
	}
	add(t, web,
		&applog.Application{Company: "Alpha", CompanyID: alpha.Sponsor.ID, Stage: applog.ToApply},
		&applog.Application{Company: "Beta", CompanyID: beta.Sponsor.ID, Stage: applog.ToApply})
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
		apps = append(apps, &applog.Application{Company: "Example", Stage: applog.ToApply})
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
