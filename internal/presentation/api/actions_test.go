package api

import (
	"context"
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

// fakeOutside is Gmail, the job sites, the register, the websites and pg_dump.
type fakeOutside struct {
	sponsors []vacancy.Sponsor
	emails   int
	jobs     []vacancy.Job
	err      error
	during   func()
}

func (o *fakeOutside) Download(_ context.Context, _ func(context.Context, []string) ([]string, error), save func([]mail.Message, int) error) error {
	for i := range o.emails {
		part := []mail.Message{{Email: mail.Email{ID: strconv.Itoa(i)}, Raw: []byte("{}")}}
		if err := save(part, 2); err != nil {
			return err
		}
	}
	return o.err
}

func (o *fakeOutside) FetchAll(boards []company.Board) (fetched []company.Fetched) {
	if o.during != nil {
		o.during()
	}
	for _, board := range boards {
		fetched = append(fetched, company.Fetched{Board: board, Jobs: o.jobs})
	}
	return fetched
}

func (o *fakeOutside) Sponsors() ([]vacancy.Sponsor, error) { return o.sponsors, o.err }

func (o *fakeOutside) Search(sponsors []vacancy.Sponsor) (found []company.Found) {
	for _, sponsor := range sponsors {
		found = append(found, company.Found{Board: company.Board{Sponsor: sponsor}})
	}
	return found
}

func (o *fakeOutside) Make(context.Context) (io.ReadCloser, int, error) {
	return io.NopCloser(strings.NewReader("all rows")), 0, o.err
}

func addCompany(t *testing.T, api *testAPI) {
	t.Helper()
	api.exec(t, "INSERT INTO companies (id, name, kvk, board, slug) VALUES ($1, 'New Company', '', 'page', 'https://example.com')", testdb.ID(1))
}

func TestFindJobsAnswersWithTheNewApplications(t *testing.T) {
	api := newAPI(t)
	addCompany(t, api)
	api.outside.jobs = []vacancy.Job{{Role: "Backend Engineer", Location: "Utrecht", URL: "https://example.com/2"}}
	got := decode[foundJobs](t, api.ask(http.MethodPost, "/api/jobs/find", ""))
	if rows := api.stored(t); len(got.Added) != 1 || len(rows) != 1 || rows[0].ID != got.Added[0] {
		t.Errorf("got %v, and %d are stored", got.Added, len(rows))
	}
}

func TestFindJobsWithoutNewOnes(t *testing.T) {
	api := newAPI(t)
	addCompany(t, api)
	if got := api.ask(http.MethodPost, "/api/jobs/find", "").Body.String(); got != `{"added":[]}` {
		t.Errorf("got %s", got)
	}
}

func TestASecondClickIsRefusedWhileTheFirstOneWorks(t *testing.T) {
	api := newAPI(t)
	api.outside.during = func() {
		wantProblem(t, api.ask(http.MethodPost, "/api/backup", ""), http.StatusConflict, "still being worked on")
	}
	api.ask(http.MethodPost, "/api/jobs/find", "")
}

func TestCheckEmailSendsItsProgressAndThenTheResult(t *testing.T) {
	for name, tt := range map[string]struct {
		emails int
		err    error
		want   string
	}{
		"done":                 {2, nil, `{"done":1,"total":2}|{"done":2,"total":2}|{"added":2,"more":false}|`},
		"no time for the rest": {1, context.DeadlineExceeded, `{"done":1,"total":2}|{"added":1,"more":true}|`},
		"failed":               {0, errors.New("Gmail is down"), `{"problem":"Gmail is down"}|`},
	} {
		t.Run(name, func(t *testing.T) {
			api := newAPI(t)
			api.outside.emails, api.outside.err = tt.emails, tt.err
			answer := api.ask(http.MethodPost, "/api/email/check", "")
			if got := strings.ReplaceAll(answer.Body.String(), "\n", "|"); got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
			if !answer.Flushed {
				t.Error("the browser sees nothing until everything is done")
			}
		})
	}
}

func TestBackupIsAFile(t *testing.T) {
	answer := newAPI(t).ask(http.MethodPost, "/api/backup", "")
	if name := answer.Header().Get("Content-Disposition"); answer.Body.String() != "all rows" || name != `attachment; filename="job-finder-2026-12-30.dump"` {
		t.Errorf("got %s as %s", answer.Body, name)
	}
}

func TestABackupThatFailsIsNotAFile(t *testing.T) {
	api := newAPI(t)
	api.outside.err = errors.New("disk full")
	answer := api.ask(http.MethodPost, "/api/backup", "")
	wantProblem(t, answer, http.StatusInternalServerError, "Something went wrong")
	if answer.Header().Get("Content-Disposition") != "" {
		t.Error("the browser would save the problem as a backup")
	}
}

func TestOnlyAClickStartsWork(t *testing.T) {
	api := newAPI(t)
	for _, path := range []string{"/api/jobs/find", "/api/email/check", "/api/register/download", "/api/websites/find", "/api/backup"} {
		if got := api.ask(http.MethodGet, path, "").Code; got != http.StatusMethodNotAllowed {
			t.Errorf("%s: got %d", path, got)
		}
	}
}
