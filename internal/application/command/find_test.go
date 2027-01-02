package command

import (
	"errors"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func later(c testCommands, passed time.Duration) {
	c.Now = func() time.Time { return time.Now().Add(passed) }
}

func TestFindJobsReadsThePageAgainOnlyAfterAWhile(t *testing.T) {
	for name, tt := range map[string]struct {
		age  time.Duration
		want int
	}{"just read": {0, 0}, "read before": {staysChecked + time.Minute, 1}} {
		t.Run(name, func(t *testing.T) {
			c := commandsWithJob(t)
			sites := &fakeSites{jobs: []vacancy.Job{exampleJob}}
			c.JobSites = sites
			later(c, tt.age)
			if ids := findJobs(t, c); len(ids) != 1 || sites.downloads != tt.want {
				t.Errorf("got %v after %d downloads, want %d", ids, sites.downloads, tt.want)
			}
		})
	}
}

func TestFindJobsReadsOnlyThePagesOfWhatItPicks(t *testing.T) {
	c := commandsWithJob(t)
	testdb.AddCompany(t, c.pool, company.Board{Sponsor: vacancy.Sponsor{Name: "Without Jobs"}, Kind: "page", Slug: "https://other.example"})
	sites := &countingSites{fakeSites: fakeSites{jobs: []vacancy.Job{exampleJob}}}
	c.JobSites = sites
	later(c, staysChecked+time.Minute)
	findJobs(t, c)
	if sites.boards != 1 {
		t.Errorf("read %d pages", sites.boards)
	}
}

type countingSites struct {
	fakeSites
	boards int
}

func (s *countingSites) FetchAll(boards []company.Board) []company.Fetched {
	s.boards += len(boards)
	return s.fakeSites.FetchAll(boards)
}

func TestFindJobsLeavesOutAJobThatIsGone(t *testing.T) {
	c := commandsWithJob(t)
	c.JobSites = &fakeSites{}
	later(c, staysChecked+time.Minute)
	if ids := findJobs(t, c); len(ids) != 0 {
		t.Errorf("got %v", ids)
	}
}

type brokenSites struct{}

func (brokenSites) ReadDetails([]vacancy.Job) []vacancy.Job { return nil }

func (brokenSites) FetchAll(boards []company.Board) (fetched []company.Fetched) {
	for _, board := range boards {
		fetched = append(fetched, company.Fetched{Board: board, Err: errors.New("down")})
	}
	return fetched
}

func TestFindJobsLeavesOutAJobThatCannotBeChecked(t *testing.T) {
	c := commandsWithJob(t)
	c.JobSites = brokenSites{}
	later(c, staysChecked+time.Minute)
	if ids := findJobs(t, c); len(ids) != 0 {
		t.Errorf("got %v", ids)
	}
}

func TestFindJobsLeavesOutAnOldJob(t *testing.T) {
	c := commandsWithJob(t)
	old := exampleJob
	old.PostedOn = time.Now().AddDate(0, -4, 0)
	c.JobSites = &fakeSites{jobs: []vacancy.Job{old}}
	later(c, staysChecked+time.Minute)
	if ids := findJobs(t, c); len(ids) != 0 {
		t.Errorf("got %v", ids)
	}
}

func commandsWithUndatedJob(t *testing.T) testCommands {
	t.Helper()
	c := newCommands(t)
	addCompany(t, c)
	undated := exampleJob
	undated.PostedOn = time.Time{}
	c.JobSites = &fakeSites{jobs: []vacancy.Job{undated}}
	must(t, download(c))
	return c
}

func TestFindJobsLeavesOutAJobWithoutDate(t *testing.T) {
	if ids := findJobs(t, commandsWithUndatedJob(t)); len(ids) != 0 {
		t.Errorf("got %v", ids)
	}
}

func TestFindJobsFindsAJobWithoutDateWhenAsked(t *testing.T) {
	if ids, err := commandsWithUndatedJob(t).FindJobs(ctx, Search{Undated: true}); err != nil || len(ids) != 1 {
		t.Errorf("got %v and %v, want one", ids, err)
	}
}

func undatedLeft(t *testing.T, c testCommands, roleType string) int {
	t.Helper()
	left, err := c.UndatedLeft(ctx, roleType)
	must(t, err)
	return left
}

func TestUndatedLeftCountsAJobWithoutDate(t *testing.T) {
	if got := undatedLeft(t, commandsWithUndatedJob(t), ""); got != 1 {
		t.Errorf("got %d, want 1", got)
	}
}

func TestUndatedLeftCountsOnlyTheType(t *testing.T) {
	if got := undatedLeft(t, commandsWithUndatedJob(t), "data"); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}

func TestUndatedLeftDoesNotCountAJobWithADate(t *testing.T) {
	if got := undatedLeft(t, commandsWithJob(t), ""); got != 0 {
		t.Errorf("got %d, want 0", got)
	}
}
