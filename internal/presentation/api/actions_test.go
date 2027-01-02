package api

import (
	"context"
	"errors"
	"fmt"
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
	asked    []string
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

func (o *fakeOutside) ReadDetails(jobs []vacancy.Job) []vacancy.Job { return jobs }

func (o *fakeOutside) FetchAll(boards []company.Board) (fetched []company.Fetched) {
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

func (o *fakeOutside) JobsPageAt(sponsor vacancy.Sponsor, website string) (company.Board, error) {
	return company.Board{Sponsor: sponsor, Kind: "page", Slug: website + "/jobs"}, o.err
}

func (o *fakeOutside) JobText(address string) (string, error) { return "The job at " + address, o.err }

func (o *fakeOutside) Make(context.Context) (io.ReadCloser, int, error) {
	return io.NopCloser(strings.NewReader("all rows")), 0, o.err
}

func (o *fakeOutside) Add(_ context.Context, id string, part int) error {
	o.asked = append(o.asked, fmt.Sprintf("/queue/%s/%d", id, part))
	return o.err
}

func addCompany(t *testing.T, api *testAPI) {
	t.Helper()
	api.exec(t, "INSERT INTO companies (id, name, kvk, board, slug) VALUES ($1, 'New Company', '', 'page', 'https://example.com')", testdb.ID(1))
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
	for _, path := range []string{"/api/jobs/find", "/api/jobs/refresh", "/api/email/check", "/api/register/download", "/api/websites/find", "/api/backup"} {
		if got := api.ask(http.MethodGet, path, "").Code; got != http.StatusMethodNotAllowed {
			t.Errorf("%s: got %d", path, got)
		}
	}
}
