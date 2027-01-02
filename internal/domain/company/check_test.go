package company

import (
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

var (
	monday  = time.Date(2026, 12, 7, 0, 0, 0, 0, time.UTC)
	tuesday = monday.AddDate(0, 0, 1)
)

var refusedOnce = Read{Problem: "https://example.com: 403 Forbidden", Failures: 1, FailingSince: &monday}

// techCompany has a website without a jobs page.
func techCompany(change func(*Company)) Company {
	c := Company{OnRegister: true, WasSearched: true, Website: "https://example.com"}
	c.Sponsor = vacancy.Sponsor{Name: "Example Software"}
	change(&c)
	return c
}

func withPage(read *Read) func(*Company) {
	return func(c *Company) { c.Kind, c.Read = "page", read }
}

func TestNeedsCheck(t *testing.T) {
	tests := []struct {
		name   string
		change func(*Company)
		want   bool
	}{
		{"no jobs page", func(*Company) {}, true},
		{"no website", func(c *Company) { c.Website = "" }, true},
		{"never searched", func(c *Company) { c.WasSearched = false }, false},
		{"not on the register", func(c *Company) { c.OnRegister = false }, false},
		{"a name that is not technical", func(c *Company) { c.Sponsor.Name = "Example Flowers" }, false},
		{"a page that was not read yet", withPage(nil), false},
		{"a page with jobs", withPage(&Read{Jobs: 3}), false},
		{"an empty page", withPage(&Read{EmptySince: &monday}), true},
		{"a page that failed once", withPage(&Read{Failures: 1, FailingSince: &monday}), false},
		{"a page that keeps failing", withPage(&Read{Failures: 3, FailingSince: &monday}), true},
		{"a page that refuses programs", withPage(&refusedOnce), true},
		{"a page that refuses, without a technical name", func(c *Company) { withPage(&refusedOnce)(c); c.Sponsor.Name = "Example Flowers" }, true},
		{"looked at", func(c *Company) { c.LookedAt = &monday }, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := techCompany(tt.change).NeedsCheck(); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestAPageThatBreaksAfterALookNeedsAnother(t *testing.T) {
	for _, tt := range []struct {
		name         string
		looked, fail time.Time
		want         bool
	}{{"broke later", monday, tuesday, true}, {"was broken already", tuesday, monday, false}} {
		t.Run(tt.name, func(t *testing.T) {
			c := techCompany(withPage(&Read{Failures: 3, FailingSince: &tt.fail}))
			c.LookedAt = &tt.looked
			if got := c.NeedsCheck(); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func TestToCheckPutsTheMostLikelyFirst(t *testing.T) {
	all := []Company{
		techCompany(func(c *Company) { c.Website = ""; c.Note = "no website" }),
		techCompany(func(c *Company) { c.Note = "no page" }),
		techCompany(func(c *Company) { withPage(&Read{EmptySince: &monday})(c); c.Note = "empty" }),
		techCompany(func(c *Company) { withPage(&Read{Failures: 3, FailingSince: &monday})(c); c.Note = "unreadable" }),
		techCompany(func(c *Company) { withPage(&Read{Jobs: 2, EmptySince: &monday})(c); c.Note = "lost its jobs" }),
	}
	want := []string{"lost its jobs", "unreadable", "empty", "no page", "no website"}
	for i, c := range ToCheck(all) {
		if c.Note != want[i] {
			t.Errorf("place %d: got %q, want %q", i+1, c.Note, want[i])
		}
	}
}
