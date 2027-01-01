package api

import (
	"compress/gzip"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/application/command"
	"github.com/agn1kobi/job-finder/internal/application/query"
	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

type testAPI struct {
	http.Handler
	pool *pgxpool.Pool
	log  *repository.Applications

	outside  *fakeOutside
	commands *command.Commands
	queries  *query.Queries
}

func newAPI(t *testing.T, applications ...*application.Application) *testAPI {
	t.Helper()
	t.Parallel()
	pool := testdb.New(t)
	outside, now := &fakeOutside{}, func() time.Time { return time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC) }
	log, companies, jobs, runs := repository.NewApplications(pool), repository.NewCompanies(pool), repository.NewJobs(pool), repository.NewRuns(pool)
	commands := &command.Commands{
		Now: now, Applications: log, Companies: companies, Jobs: jobs, Emails: repository.NewEmails(pool), Runs: runs, Tasks: repository.NewTasks(pool),
		Letters: repository.NewLetters(pool), Inbox: outside, JobSites: outside, JobPages: outside, Register: outside, Websites: outside, Backups: outside,
	}
	commands.Queue = outside
	queries := &query.Queries{Now: now, Applications: log, CompanyStore: companies, Jobs: jobs, Runs: runs, Tasks: repository.NewTasks(pool), Letters: repository.NewLetters(pool)}
	api := &testAPI{New(commands, queries, nil).Routes(), pool, log, outside, commands, queries}
	err := api.log.Update(context.Background(), func(log *application.Log) error {
		log.Applications = applications
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return api
}

func (api *testAPI) ask(method, path, body string, headers ...string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, path, strings.NewReader(body))
	for i := 0; i < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}
	answer := httptest.NewRecorder()
	api.ServeHTTP(answer, request)
	return answer
}

func (api *testAPI) exec(t *testing.T, sql string, values ...any) {
	t.Helper()
	if _, err := api.pool.Exec(context.Background(), sql, values...); err != nil {
		t.Fatal(err)
	}
}

func (api *testAPI) stored(t *testing.T) []*application.Application {
	t.Helper()
	log, err := api.log.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return log.Applications
}

func decode[T any](t *testing.T, answer *httptest.ResponseRecorder) (content T) {
	t.Helper()
	if answer.Code != http.StatusOK {
		t.Fatalf("got %d: %s", answer.Code, answer.Body)
	}
	if err := json.Unmarshal(answer.Body.Bytes(), &content); err != nil {
		t.Fatal(err)
	}
	return content
}

func wantProblem(t *testing.T, answer *httptest.ResponseRecorder, status int, text string) {
	t.Helper()
	if answer.Code != status || !strings.Contains(answer.Body.String(), `{"problem":"`) || !strings.Contains(answer.Body.String(), text) {
		t.Errorf("got %d %s, want %d and %q", answer.Code, answer.Body, status, text)
	}
}

func TestAnswersAreSmallWhenTheBrowserAllowsIt(t *testing.T) {
	answer := newAPI(t).ask(http.MethodGet, "/api/applications", "", "Accept-Encoding", "gzip")
	content, err := gzip.NewReader(answer.Body)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.NewDecoder(content).Decode(&applicationList{}); err != nil {
		t.Error(err)
	}
}

func TestADatabaseErrorStaysInTheLog(t *testing.T) {
	api := newAPI(t)
	api.pool.Close()
	answer := api.ask(http.MethodGet, "/api/applications", "")
	wantProblem(t, answer, http.StatusInternalServerError, "Something went wrong")
	if strings.Contains(answer.Body.String(), "closed pool") {
		t.Errorf("the answer shows the error itself: %s", answer.Body)
	}
}
