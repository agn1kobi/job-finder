package command

import (
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

type fakeRegister struct {
	size int
	err  error
}

func (r fakeRegister) Sponsors() (sponsors []vacancy.Sponsor, err error) {
	for i := range r.size {
		sponsors = append(sponsors, vacancy.Sponsor{Name: fmt.Sprintf("Example %d", i), KvK: fmt.Sprint(i)})
	}
	return sponsors, r.err
}

// fakeWebsites finds nothing, and every search takes a minute.
type fakeWebsites struct{ now time.Time }

func (w *fakeWebsites) Search(sponsors []vacancy.Sponsor) (found []company.Found) {
	w.now = w.now.Add(time.Minute)
	for _, sponsor := range sponsors {
		found = append(found, company.Found{Board: company.Board{Sponsor: sponsor}})
	}
	return found
}

func (w *fakeWebsites) JobsPageAt(vacancy.Sponsor, string) (company.Board, error) {
	return company.Board{}, nil
}

func commandsWithRegister(t *testing.T, size int) testCommands {
	t.Helper()
	c, websites := newCommands(t), &fakeWebsites{now: time.Now()}
	c.Register, c.Websites = fakeRegister{size: size}, websites
	c.Now = func() time.Time { return websites.now }
	_, err := c.DownloadRegister(ctx)
	must(t, err)
	return c
}

func TestDownloadRegisterCountsTheCompanies(t *testing.T) {
	c := newCommands(t)
	c.Register = fakeRegister{size: 3}
	if got, err := c.DownloadRegister(ctx); err != nil || got != 3 {
		t.Errorf("got %d and %v, want 3", got, err)
	}
}

func TestDownloadRegisterIsRecorded(t *testing.T) {
	c := commandsWithRegister(t, 3)
	history, err := c.Runs.History(ctx, health.Register)
	if err != nil || len(history.Worked) != 1 || history.Worked[0].Found != 3 {
		t.Errorf("got %+v and %v", history, err)
	}
}

func TestARegisterThatFailsChangesNothing(t *testing.T) {
	c := commandsWithRegister(t, 3)
	c.Register = fakeRegister{err: errors.New("down")}
	if _, err := c.DownloadRegister(ctx); err == nil {
		t.Fatal("got no problem")
	}
	if todo, err := c.Companies.Searched(ctx); err != nil || len(todo) != 3 {
		t.Errorf("got %d companies and %v, want 3", len(todo), err)
	}
}

func TestFindWebsitesTellsItsProgress(t *testing.T) {
	var got []int
	_, _, err := commandsWithRegister(t, searchTogether+1).FindWebsites(ctx, time.Hour, func(done, total int) error { got = append(got, done, total); return nil })
	if err != nil || fmt.Sprint(got) != "[100 101 101 101]" {
		t.Errorf("got %v and %v", got, err)
	}
}

func TestFindWebsitesGoesOnWhereItStopped(t *testing.T) {
	c := commandsWithRegister(t, searchTogether+1)
	for _, want := range []struct {
		checked int
		more    bool
	}{{searchTogether, true}, {1, false}, {0, false}} {
		checked, more, err := c.FindWebsites(ctx, time.Second, ignore)
		if err != nil || checked != want.checked || more != want.more {
			t.Errorf("got %d, %v and %v, want %+v", checked, more, err, want)
		}
	}
}

func TestFindWebsitesKeepsWhatWasKnown(t *testing.T) {
	c := commandsWithRegister(t, 1)
	all, err := c.Companies.Searched(ctx)
	must(t, err)
	page := company.Board{Sponsor: all[0].Sponsor, Kind: "page", Slug: "https://example.com/jobs"}
	must(t, c.Companies.SaveFound(ctx, []company.Found{{Board: page, Website: "https://example.com"}}))
	_, err = c.pool.Exec(ctx, "UPDATE companies SET checked_on = '2026-12-01'")
	must(t, err)
	if checked, _, err := c.FindWebsites(ctx, time.Hour, ignore); err != nil || checked != 1 {
		t.Fatalf("checked %d and %v", checked, err)
	}
	if boards, err := c.Companies.BoardsReadBefore(ctx, time.Now()); err != nil || len(boards) != 1 || boards[0] != page {
		t.Errorf("got %v and %v", boards, err)
	}
}
