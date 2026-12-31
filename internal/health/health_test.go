package health

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/testdb"
)

func TestReport(t *testing.T) {
	now := time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)
	// before is a run of the jobs command that ended this long ago.
	before := func(ago time.Duration, found int, problem string) run {
		return run{FinishedAt: now.Add(-ago), Found: found, Problem: problem}
	}
	tests := []struct {
		name string
		runs []run // oldest first
		want string
		bad  bool
	}{
		{"never", nil, "Jobs: never downloaded. This is too old. Run the jobs command", true},
		{"fresh", []run{before(time.Minute, 100, "")}, "Jobs: just updated", false},
		{"exactly at the limit", []run{before(48*time.Hour, 100, "")}, "Jobs: updated 2 days ago", false},
		{"too old", []run{before(73*time.Hour, 100, "")}, "Jobs: updated 3 days ago. This is too old. Run the jobs command", true},
		{"failed after it worked", []run{before(5*time.Hour, 100, ""), before(time.Hour, 0, "no internet")},
			"Jobs: updated 5 hours ago. The last try failed: no internet. Run the jobs command", true},
		{"works again after a failure", []run{before(5*time.Hour, 0, "no internet"), before(time.Hour, 100, "")}, "Jobs: updated an hour ago", false},
		{"half is still normal", []run{before(5*time.Hour, 100, ""), before(time.Hour, 50, "")}, "Jobs: updated an hour ago", false},
		{"much less than before", []run{before(5*time.Hour, 100, ""), before(time.Hour, 49, "")},
			"Jobs: updated an hour ago. It found only 49, and 100 the time before. Run the jobs command", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			pool := testdb.New(t)
			for _, r := range tt.runs {
				if _, err := pool.Exec(ctx, `INSERT INTO runs (command, started_at, finished_at, found, failed, problem)
					VALUES ('jobs', $1, $1, $2, 0, $3)`, r.FinishedAt, r.Found, r.Problem); err != nil {
					t.Fatal(err)
				}
			}
			report, err := NewStore(pool).Report(ctx, now)
			if err != nil || len(report) != len(checks) {
				t.Fatalf("got %v and %v", report, err)
			}
			if got := report[1]; got.Text != tt.want || got.Bad != tt.bad {
				t.Errorf("\n got %+v\nwant %q, bad %v", got, tt.want, tt.bad)
			}
		})
	}
}

func TestRecordKeepsTheErrorOfTheDownload(t *testing.T) {
	ctx := context.Background()
	store := NewStore(testdb.New(t))
	broken := errors.New("no internet")
	if err := store.Record(ctx, Sync, func() (Result, error) { return Result{Found: 3}, nil }); err != nil {
		t.Fatal(err)
	}
	if err := store.Record(ctx, Sync, func() (Result, error) { return Result{}, broken }); !errors.Is(err, broken) {
		t.Errorf("got %v, want the error of the download", err)
	}
	report, err := store.Report(ctx, time.Now())
	if err != nil || !strings.Contains(report[0].Text, "just updated. The last try failed: no internet") {
		t.Errorf("got %v and %v", report, err)
	}
}
