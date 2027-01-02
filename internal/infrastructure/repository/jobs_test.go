package repository

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

var (
	alpha = company.Board{Sponsor: vacancy.Sponsor{ID: testdb.ID(1), Name: "Alpha", KvK: "1"}, Kind: "page", Slug: "https://alpha.example/jobs"}
	beta  = company.Board{Sponsor: vacancy.Sponsor{ID: testdb.ID(2), Name: "Beta", KvK: "2"}, Kind: "page", Slug: "https://beta.example/jobs"}
)

func newJobs(t *testing.T) (*Jobs, *pgxpool.Pool) {
	t.Helper()
	pool := testdb.New(t)
	testdb.AddCompany(t, pool, alpha)
	testdb.AddCompany(t, pool, beta)
	return NewJobs(pool), pool
}

func read(b company.Board, roles ...string) company.Fetched {
	result := company.Fetched{Board: b}
	for _, role := range roles {
		result.Jobs = append(result.Jobs, vacancy.Job{Company: b.Sponsor.Name, KvK: b.Sponsor.KvK, Role: role})
	}
	return result
}

func failed(b company.Board) company.Fetched {
	return company.Fetched{Board: b, Err: errors.New("down")}
}

func saveJobs(t *testing.T, store *Jobs, results ...company.Fetched) {
	t.Helper()
	if err := store.Save(context.Background(), results); err != nil {
		t.Fatal(err)
	}
}

func openRoles(t *testing.T, store *Jobs) []string {
	t.Helper()
	jobs, err := store.Open(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	var roles []string
	for _, job := range jobs {
		roles = append(roles, job.Company+" "+job.Role)
	}
	slices.Sort(roles)
	return roles
}

func daysPass(t *testing.T, pool *pgxpool.Pool, days int) {
	t.Helper()
	_, err := pool.Exec(context.Background(), `UPDATE jobs SET first_seen = first_seen - make_interval(days => $1),
		last_seen = last_seen - make_interval(days => $1)`, days)
	if err != nil {
		t.Fatal(err)
	}
}

func TestWhichJobsStayOpen(t *testing.T) {
	tests := []struct {
		name string
		days int
		then []company.Fetched
		want []string
	}{
		{"a download of only one company", 8, []company.Fetched{read(beta, "Engineer")}, []string{"Alpha Developer", "Alpha Tester", "Beta Engineer"}},
		{"nothing changed", 1, []company.Fetched{read(alpha, "Developer", "Tester"), read(beta, "Engineer")},
			[]string{"Alpha Developer", "Alpha Tester", "Beta Engineer"}},
		{"one is new and one is gone", 1, []company.Fetched{read(alpha, "Developer", "Analyst"), read(beta, "Engineer")},
			[]string{"Alpha Analyst", "Alpha Developer", "Beta Engineer"}},
		{"a board with no jobs left", 1, []company.Fetched{read(alpha), read(beta, "Engineer")}, []string{"Beta Engineer"}},
		{"a board that failed keeps its jobs", 6, []company.Fetched{failed(alpha), read(beta, "Engineer")},
			[]string{"Alpha Developer", "Alpha Tester", "Beta Engineer"}},
		{"a board that fails for more than a week", 8, []company.Fetched{failed(alpha), read(beta, "Engineer")}, []string{"Beta Engineer"}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			store, pool := newJobs(t)
			saveJobs(t, store, read(alpha, "Developer", "Tester"), read(beta, "Engineer"))
			daysPass(t, pool, tt.days)
			saveJobs(t, store, tt.then...)
			if got := openRoles(t, store); !slices.Equal(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func loseJobsPage(t *testing.T, pool *pgxpool.Pool, b company.Board) {
	t.Helper()
	if err := NewCompanies(pool).SaveFound(context.Background(), []company.Found{{Board: company.Board{Sponsor: b.Sponsor}}}); err != nil {
		t.Fatal(err)
	}
}

func TestACompanyWithoutAJobsPageHasNoOpenJobs(t *testing.T) {
	store, pool := newJobs(t)
	saveJobs(t, store, read(alpha, "Developer"), read(beta, "Engineer"))
	loseJobsPage(t, pool, alpha)
	saveJobs(t, store, read(beta, "Engineer"))
	if got := openRoles(t, store); !slices.Equal(got, []string{"Beta Engineer"}) {
		t.Errorf("got %v", got)
	}
}

func TestAnotherPageWasNeverRead(t *testing.T) {
	store, pool := newJobs(t)
	saveJobs(t, store, read(alpha), failed(beta))
	moved := beta
	moved.Slug = "https://beta.example/careers"
	companies := NewCompanies(pool)
	for _, tt := range []struct {
		name  string
		found company.Board
		want  []company.Board
	}{{"the same page", beta, nil}, {"another page", moved, []company.Board{moved}}} {
		t.Run(tt.name, func(t *testing.T) {
			if err := companies.SaveFound(context.Background(), []company.Found{{Board: tt.found}}); err != nil {
				t.Fatal(err)
			}
			if got, err := companies.BoardsReadBefore(context.Background(), time.Now().Add(-time.Hour)); err != nil || !slices.Equal(got, tt.want) {
				t.Errorf("got %v and %v", got, err)
			}
		})
	}
}

func TestBoardsThatWereReadLongAgo(t *testing.T) {
	store, pool := newJobs(t)
	saveJobs(t, store, read(alpha), read(beta))
	got, err := NewCompanies(pool).BoardsReadBefore(context.Background(), time.Now().Add(time.Minute))
	if err != nil || !slices.Equal(got, []company.Board{alpha, beta}) {
		t.Errorf("got %v and %v", got, err)
	}
}

func TestCountHasOpenJobsAndBrokenPages(t *testing.T) {
	store, _ := newJobs(t)
	saveJobs(t, store, read(alpha, "Developer", "Tester"), failed(beta))
	if got, err := store.Count(context.Background()); err != nil || got.Found != 2 || got.Failed != 1 {
		t.Errorf("got %+v and %v", got, err)
	}
}

func TestFirstSeenStaysWhenAJobComesBack(t *testing.T) {
	store, pool := newJobs(t)
	saveJobs(t, store, read(alpha, "Developer"))
	daysPass(t, pool, 3)
	saveJobs(t, store, read(alpha))
	daysPass(t, pool, 1)
	saveJobs(t, store, read(alpha, "Developer"))

	if got := openRoles(t, store); len(got) != 1 {
		t.Errorf("open = %v, want the job back", got)
	}
	var days int
	err := pool.QueryRow(context.Background(), "SELECT extract(day FROM now() - min(first_seen))::int FROM jobs").Scan(&days)
	if err != nil || days != 4 {
		t.Errorf("first seen %d days ago and %v, want 4", days, err)
	}
}

func TestAJobThatCameLaterIsSeenLater(t *testing.T) {
	store, pool := newJobs(t)
	saveJobs(t, store, read(alpha, "Developer"))
	daysPass(t, pool, 3)
	saveJobs(t, store, read(alpha, "Developer", "Tester"))
	jobs, err := store.Open(context.Background())
	if err != nil || len(jobs) != 2 {
		t.Fatalf("got %v and %v", jobs, err)
	}
	seen := map[string]time.Time{}
	for _, job := range jobs {
		seen[job.Role] = job.FirstSeen
	}
	if !seen["Tester"].After(seen["Developer"]) {
		t.Errorf("got %v", seen)
	}
}

func TestSaveKeepsEveryDetail(t *testing.T) {
	store, _ := newJobs(t)
	dated := vacancy.Job{CompanyID: alpha.Sponsor.ID, Company: "Alpha", KvK: "1", Role: "Developer", URL: "https://example.com/1", Location: "Utrecht",
		PostedOn: time.Date(2026, 12, 5, 0, 0, 0, 0, time.UTC)}
	undated := vacancy.Job{CompanyID: alpha.Sponsor.ID, Company: "Alpha", KvK: "1", Role: "Zero \x00 and old \xe9"}
	saveJobs(t, store, company.Fetched{Board: alpha, Jobs: []vacancy.Job{dated, undated, dated}})

	got, err := store.Open(context.Background())
	for i := range got {
		got[i].ID = "" // which of the two comes first does not matter
		got[i].FirstSeen = time.Time{}
	}
	undated.Role = "Zero  and old \uFFFD"
	if err != nil || len(got) != 2 || !slices.Contains(got, dated) || !slices.Contains(got, undated) {
		t.Errorf("got %+v and %v", got, err)
	}
}

func detailsToRead(t *testing.T, store *Jobs) []vacancy.Job {
	t.Helper()
	jobs, err := store.DetailsToRead(context.Background(), []string{alpha.Sponsor.ID})
	if err != nil {
		t.Fatal(err)
	}
	return jobs
}

func undatedAtAlpha() company.Fetched {
	return company.Fetched{Board: alpha, Jobs: []vacancy.Job{{Role: "Engineer", URL: "https://alpha.example/1"}}}
}

func saveDate(t *testing.T, store *Jobs, posted time.Time) {
	t.Helper()
	jobs := detailsToRead(t, store)
	if len(jobs) != 1 {
		t.Fatalf("got %v, want one job", jobs)
	}
	jobs[0].PostedOn = posted
	if err := store.SaveDetails(context.Background(), jobs); err != nil {
		t.Fatal(err)
	}
}

func TestDetailsToReadLeavesOutAJobWithADate(t *testing.T) {
	store, _ := newJobs(t)
	dated := undatedAtAlpha()
	dated.Jobs[0].PostedOn = time.Now()
	saveJobs(t, store, dated)
	if got := detailsToRead(t, store); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestDetailsToReadLeavesOutAnotherCompany(t *testing.T) {
	store, _ := newJobs(t)
	saveJobs(t, store, company.Fetched{Board: beta, Jobs: undatedAtAlpha().Jobs})
	if got := detailsToRead(t, store); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestAPageWithoutDateIsReadOnce(t *testing.T) {
	store, _ := newJobs(t)
	saveJobs(t, store, undatedAtAlpha())
	saveDate(t, store, time.Time{})
	if got := detailsToRead(t, store); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestTheDateOfAJobStaysAfterTheNextRefresh(t *testing.T) {
	store, _ := newJobs(t)
	posted := time.Date(2026, 12, 8, 0, 0, 0, 0, time.UTC)
	saveJobs(t, store, undatedAtAlpha())
	saveDate(t, store, posted)
	saveJobs(t, store, undatedAtAlpha())
	jobs, err := store.Open(context.Background())
	if err != nil || len(jobs) != 1 || !jobs[0].PostedOn.Equal(posted) {
		t.Errorf("got %v and %v", jobs, err)
	}
}

func TestThePlaceOfAJobStaysAfterTheNextRefresh(t *testing.T) {
	store, _ := newJobs(t)
	saveJobs(t, store, undatedAtAlpha())
	jobs := detailsToRead(t, store)
	jobs[0].Location = "Delft"
	if err := store.SaveDetails(context.Background(), jobs); err != nil {
		t.Fatal(err)
	}
	saveJobs(t, store, undatedAtAlpha())
	if jobs, err := store.Open(context.Background()); err != nil || len(jobs) != 1 || jobs[0].Location != "Delft" {
		t.Errorf("got %v and %v", jobs, err)
	}
}
