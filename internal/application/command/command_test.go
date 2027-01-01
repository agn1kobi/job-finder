package command

import (
	"context"
	"errors"
	"io"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

var ctx = context.Background()

func must(t *testing.T, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func addCompany(t *testing.T, c testCommands) {
	t.Helper()
	testdb.AddCompany(t, c.pool, company.Board{Sponsor: vacancy.Sponsor{Name: "Example", KvK: "1"}, Kind: "page", Slug: "https://example.com"})
}

func commandsWithJob(t *testing.T) testCommands {
	t.Helper()
	c := newCommands(t)
	addCompany(t, c)
	c.JobSites = &fakeSites{jobs: []vacancy.Job{{Role: "Backend Engineer", Location: "Utrecht", URL: "https://example.com/1"}}}
	must(t, download(c))
	return c
}

func loadLog(t *testing.T, c testCommands) *application.Log {
	t.Helper()
	log, err := repository.NewApplications(c.pool).Load(ctx)
	must(t, err)
	return log
}

func findJobs(t *testing.T, c testCommands) []string {
	t.Helper()
	ids, err := c.FindJobs(ctx, "")
	must(t, err)
	return ids
}

func TestFindJobsOfAnotherTypeAddsNothing(t *testing.T) {
	if ids, err := commandsWithJob(t).FindJobs(ctx, "data"); err != nil || len(ids) != 0 {
		t.Errorf("got %v and %v", ids, err)
	}
}

func TestFindJobsReturnsTheNewApplications(t *testing.T) {
	c := commandsWithJob(t)
	ids := findJobs(t, c)
	if len(ids) != 1 {
		t.Fatalf("got %v, want one", ids)
	}
	if row, err := loadLog(t, c).Find(ids[0]); err != nil || row.Role != "Backend Engineer" {
		t.Errorf("got %+v and %v", row, err)
	}
}

func TestFindJobsAddsAJobOnlyOnce(t *testing.T) {
	c := commandsWithJob(t)
	findJobs(t, c)
	if ids := findJobs(t, c); len(ids) != 0 {
		t.Errorf("got %v again", ids)
	}
}

func refresh(t *testing.T, c testCommands) {
	t.Helper()
	_, err := c.RefreshJobs(ctx, time.Hour, ignore)
	must(t, err)
}

func TestRefreshJobsDownloadsOnlyWhenTheJobsAreOld(t *testing.T) {
	for name, tt := range map[string]struct {
		age  time.Duration
		want int
	}{"fresh": {time.Hour, 0}, "old": {jobsStayFresh + time.Hour, 1}} {
		t.Run(name, func(t *testing.T) {
			c, sites := commandsWithJob(t), &fakeSites{}
			c.JobSites = sites
			c.Now = func() time.Time { return time.Now().Add(tt.age) }
			refresh(t, c)
			if sites.downloads != tt.want {
				t.Errorf("downloaded %d times, want %d", sites.downloads, tt.want)
			}
		})
	}
}

func TestRefreshJobsReadsANewPageEvenWhenTheOthersAreFresh(t *testing.T) {
	c, sites := newCommands(t), &fakeSites{}
	must(t, download(c))
	addCompany(t, c)
	c.JobSites = sites
	refresh(t, c)
	if sites.downloads != 1 {
		t.Errorf("downloaded %d times", sites.downloads)
	}
}

func TestRefreshJobsAddsNothingToTheList(t *testing.T) {
	c := commandsWithJob(t)
	refresh(t, c)
	if log := loadLog(t, c); len(log.Applications) != 0 {
		t.Errorf("got %d", len(log.Applications))
	}
}

func TestFindJobsDownloadsNothingEvenWhenTheJobsAreOld(t *testing.T) {
	c, sites := commandsWithJob(t), &fakeSites{}
	c.JobSites = sites
	c.Now = func() time.Time { return time.Now().Add(jobsStayFresh + time.Hour) }
	if ids := findJobs(t, c); len(ids) != 1 || sites.downloads != 0 {
		t.Errorf("got %v after %d downloads", ids, sites.downloads)
	}
}

func TestASecondClickWhileTheFirstOneWorks(t *testing.T) {
	c := newCommands(t)
	for name, work := range map[string]func() error{
		"email":    func() error { _, err := c.CheckEmail(ctx, nil); return err },
		"jobs":     func() error { _, err := c.FindJobs(ctx, ""); return err },
		"refresh":  func() error { _, err := c.RefreshJobs(ctx, time.Hour, ignore); return err },
		"register": func() error { _, err := c.DownloadRegister(ctx); return err },
		"websites": func() error { _, _, err := c.FindWebsites(ctx, time.Hour, ignore); return err },
		"backup":   func() error { return c.Backup(ctx, io.Discard) },
	} {
		t.Run(name, func(t *testing.T) {
			c.working.Store(name, true)
			if err := work(); !errors.Is(err, ErrBusy) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestMoveToChangesTheStage(t *testing.T) {
	c := commandsWithJob(t)
	id := findJobs(t, c)[0]
	must(t, c.MoveTo(ctx, id, "applied"))
	if row, err := loadLog(t, c).Find(id); err != nil || row.Stage != application.Applied {
		t.Errorf("got %+v and %v", row, err)
	}
}

func TestMoveToAnUnknownApplication(t *testing.T) {
	c := newCommands(t)
	if err := c.MoveTo(ctx, "no id", "applied"); !errors.Is(err, application.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestFindJobsSuggestsAnotherRoleWhereYouApplied(t *testing.T) {
	c := commandsWithJob(t)
	err := c.Applications.Update(ctx, func(log *application.Log) error {
		log.Applications = append(log.Applications, &application.Application{Company: "Example", Role: "Another Role", Stage: application.Applied})
		return nil
	})
	must(t, err)
	if ids := findJobs(t, c); len(ids) != 1 {
		t.Errorf("got %v, want the job", ids)
	}
}
