package command

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/infrastructure/backup"
	"github.com/agn1kobi/job-finder/internal/infrastructure/gmail"
	"github.com/agn1kobi/job-finder/internal/infrastructure/jobsite"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func gmailWithOneEmail(w http.ResponseWriter, r *http.Request) {
	if path.Base(r.URL.Path) == "messages" {
		fmt.Fprint(w, `{"messages": [{"id": "a"}]}`)
		return
	}
	body := base64.URLEncoding.EncodeToString([]byte("Thank you for applying."))
	fmt.Fprintf(w, `{"threadId": "t", "internalDate": "1796725434000", "payload": {"mimeType": "text/plain", "headers": [
		{"name": "Subject", "value": "Your application for Data Engineer"}, {"name": "From", "value": "jobs@example.com"}], "body": {"data": %q}}}`, body)
}

func ignore(int, int) error { return nil }

// testCommands downloads for real, but from a fake web.
type testCommands struct {
	*Commands
	pool *pgxpool.Pool
}

func newCommands(t *testing.T) testCommands {
	t.Helper()
	pool := testdb.New(t)
	return testCommands{&Commands{
		Now: time.Now, Applications: repository.NewApplications(pool), Companies: repository.NewCompanies(pool),
		Jobs: repository.NewJobs(pool), Emails: repository.NewEmails(pool), Runs: repository.NewRuns(pool), Tasks: repository.NewTasks(pool),
		Inbox: gmailAt(gmailWithOneEmail), JobSites: &fakeSites{}, Backups: backup.Maker{Pool: pool},
	}, pool}
}

func gmailAt(answer fakeweb.Func) *gmail.Account {
	return &gmail.Account{Address: "https://gmail.example", Connect: func(context.Context) (*http.Client, error) {
		return &http.Client{Transport: answer}, nil
	}}
}

// fakeSites has the same jobs for every company, and counts how often it is asked.
type fakeSites struct {
	jobs      []vacancy.Job
	downloads int
	postedOn  time.Time // on the page of each job
	pagesRead int
}

func (s *fakeSites) ReadDetails(jobs []vacancy.Job) []vacancy.Job {
	s.pagesRead += len(jobs)
	for i := range jobs {
		jobs[i].PostedOn = s.postedOn
	}
	return jobs
}

func (s *fakeSites) FetchAll(boards []company.Board) (fetched []company.Fetched) {
	s.downloads++
	for _, board := range boards {
		fetched = append(fetched, company.Fetched{Board: board, Jobs: s.jobs})
	}
	return fetched
}

func emailStatus(t *testing.T, c testCommands) string {
	t.Helper()
	histories, err := repository.NewRuns(c.pool).Histories(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return health.Report(histories, time.Now())[0].Text
}

func TestEmailCountsWhatIsNew(t *testing.T) {
	if added, err := newCommands(t).CheckEmail(context.Background(), ignore); err != nil || added != 1 {
		t.Errorf("got %d and %v, want 1", added, err)
	}
}

func TestEmailIsRecorded(t *testing.T) {
	c := newCommands(t)
	if _, err := c.CheckEmail(context.Background(), ignore); err != nil {
		t.Fatal(err)
	}
	if got := emailStatus(t, c); got != "Email: just updated" {
		t.Errorf("got %q", got)
	}
}

func TestEmailAddsTheApplicationThatItConfirms(t *testing.T) {
	c := newCommands(t)
	if _, err := c.CheckEmail(context.Background(), ignore); err != nil {
		t.Fatal(err)
	}
	log, err := repository.NewApplications(c.pool).Load(context.Background())
	if err != nil || len(log.Applications) != 1 || log.Applications[0].Role != "Data Engineer" {
		t.Errorf("got %+v and %v", log, err)
	}
}

func TestAnEndedSignInIsRecorded(t *testing.T) {
	c := newCommands(t)
	ended := errors.New("sign in again")
	c.Inbox = &gmail.Account{Connect: func(context.Context) (*http.Client, error) { return nil, ended }}
	if _, err := c.CheckEmail(context.Background(), ignore); !errors.Is(err, ended) {
		t.Fatalf("got %v", err)
	}
	if got := emailStatus(t, c); !strings.Contains(got, "The last try failed: sign in again") {
		t.Errorf("got %q", got)
	}
}

type jobSite struct{ down bool }

func (site *jobSite) answer(w http.ResponseWriter, _ *http.Request) {
	if site.down {
		w.WriteHeader(http.StatusServiceUnavailable)
		return
	}
	fmt.Fprint(w, `{"jobs": [{"title": "Backend Engineer", "location": {"name": "Amsterdam"}, "first_published": "2026-12-05T03:57:35Z"}]}`)
}

func collectorWithSite(t *testing.T) (testCommands, *jobSite) {
	t.Helper()
	c, site := newCommands(t), &jobSite{}
	c.JobSites = jobsite.Sites{Internet: &http.Client{Transport: fakeweb.Func(site.answer)}}
	testdb.AddCompany(t, c.pool, company.Board{Sponsor: vacancy.Sponsor{Name: "Example", KvK: "1"}, Kind: "greenhouse", Slug: "example"})
	return c, site
}

func download(c testCommands) error {
	_, err := c.downloadJobs(ctx, c.Now().Add(time.Hour), ignore)
	return err
}

func halfADayPasses(c testCommands) {
	c.Now = func() time.Time { return time.Now().Add(jobsStayFresh + time.Minute) }
}

func addCompanies(t *testing.T, c testCommands, count int) {
	t.Helper()
	for i := range count {
		testdb.AddCompany(t, c.pool, company.Board{Sponsor: vacancy.Sponsor{Name: fmt.Sprint("Number ", i)}, Kind: "greenhouse", Slug: "example"})
	}
}

func TestJobsCountsWhatItFound(t *testing.T) {
	c, _ := collectorWithSite(t)
	must(t, download(c))
	if last, err := c.Runs.History(ctx, health.Fetch); err != nil || last.Worked[0].Found != 1 {
		t.Errorf("got %+v and %v, want 1", last, err)
	}
}

func TestJobsFailsWhenNothingCanBeRead(t *testing.T) {
	c, site := collectorWithSite(t)
	addCompanies(t, c, tooManyToBeBroken)
	site.down = true
	if err := download(c); err == nil {
		t.Error("nothing could be read, so it must say so")
	}
}

func TestAFailedDownloadKeepsTheEarlierJobs(t *testing.T) {
	c, site := collectorWithSite(t)
	must(t, download(c))
	site.down = true
	halfADayPasses(c)
	must(t, download(c))
	if open, err := c.Jobs.Open(ctx); err != nil || len(open) != 1 {
		t.Errorf("got %d jobs and %v, want the one that was read before", len(open), err)
	}
}

func TestALongDownloadStopsAndGoesOn(t *testing.T) {
	c, _ := collectorWithSite(t)
	addCompanies(t, c, boardsTogether)
	now := time.Now()
	c.Now = func() time.Time { now = now.Add(time.Second); return now }
	for _, wantMore := range []bool{true, false} {
		more, err := c.downloadJobs(ctx, now.Add(2*time.Second), ignore)
		if err != nil || more != wantMore {
			t.Errorf("got %v and %v, want %v", more, err, wantMore)
		}
	}
}

func TestBackupIsAPostgresFile(t *testing.T) {
	var file bytes.Buffer
	if err := newCommands(t).Backup(context.Background(), &file); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(file.String(), "PGDMP") {
		t.Errorf("got %d bytes that pg_restore cannot read", file.Len())
	}
}

func commandsWithUndated(t *testing.T, role string) (testCommands, *fakeSites) {
	t.Helper()
	c := newCommands(t)
	addCompany(t, c)
	job := exampleJob
	job.Role, job.PostedOn = role, time.Time{}
	sites := &fakeSites{jobs: []vacancy.Job{job}, postedOn: time.Now()}
	c.JobSites = sites
	must(t, download(c))
	return c, sites
}

func TestARefreshReadsTheDateOnThePageOfTheJob(t *testing.T) {
	c, _ := commandsWithUndated(t, "Backend Engineer")
	if ids := findJobs(t, c); len(ids) != 1 {
		t.Errorf("got %v, want one", ids)
	}
}

func TestARefreshReadsNoDateOfAJobThatDoesNotFit(t *testing.T) {
	if _, sites := commandsWithUndated(t, "Office Assistant"); sites.pagesRead != 0 {
		t.Errorf("read %d pages", sites.pagesRead)
	}
}

func TestTheNextRefreshDoesNotReadTheDateAgain(t *testing.T) {
	c, sites := commandsWithUndated(t, "Backend Engineer")
	later(c, jobsStayFresh+time.Hour)
	must(t, download(c))
	if sites.downloads != 2 || sites.pagesRead != 1 {
		t.Errorf("read %d dates in %d downloads", sites.pagesRead, sites.downloads)
	}
}
