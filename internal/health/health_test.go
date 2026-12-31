package health

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/testdb"
)

var now = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

// history builds the earlier runs of the fetch command, oldest first.
type history []run

func (h history) worked(ago time.Duration, found int) history {
	return append(h, run{FinishedAt: now.Add(-ago), Found: found})
}

func (h history) failed(ago time.Duration, problem string) history {
	return append(h, run{FinishedAt: now.Add(-ago), Problem: problem})
}

func (h history) save(t *testing.T) *Store {
	t.Helper()
	pool := testdb.New(t)
	for _, r := range h {
		if _, err := pool.Exec(context.Background(), `INSERT INTO runs (command, started_at, finished_at, found, failed, problem)
			VALUES ('fetch', $1, $1, $2, 0, $3)`, r.FinishedAt, r.Found, r.Problem); err != nil {
			t.Fatal(err)
		}
	}
	return NewStore(pool)
}

func (h history) status(t *testing.T) Status {
	t.Helper()
	report, err := h.save(t).Report(context.Background(), now)
	if err != nil || len(report) != len(checks) {
		t.Fatalf("got %v and %v", report, err)
	}
	return report[1]
}

func TestReportWhenAllIsWell(t *testing.T) {
	tests := []struct {
		name string
		runs history
		want string
	}{
		{"fresh", history{}.worked(time.Minute, 100), "Jobs: just updated"},
		{"exactly at the limit", history{}.worked(7*24*time.Hour, 100), "Jobs: updated 7 days ago"},
		{"works again after a failure", history{}.failed(5*time.Hour, "no internet").worked(time.Hour, 100), "Jobs: updated an hour ago"},
		{"half is still normal", history{}.worked(5*time.Hour, 100).worked(time.Hour, 50), "Jobs: updated an hour ago"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.runs.status(t); got.Bad || got.Text != tt.want {
				t.Errorf("\n got %+v\nwant %q, not bad", got, tt.want)
			}
		})
	}
}

func TestReportWarns(t *testing.T) {
	tests := []struct {
		name string
		runs history
		want string
	}{
		{"never", nil, "Jobs: never"},
		{"too old", history{}.worked(8*24*time.Hour, 100), "Jobs: updated 8 days ago. This is too old"},
		{"failed after it worked", history{}.worked(5*time.Hour, 100).failed(time.Hour, "no internet"), "Jobs: updated 5 hours ago. The last try failed: no internet"},
		{"much less than before", history{}.worked(5*time.Hour, 100).worked(time.Hour, 49), "Jobs: updated an hour ago. It found only 49, and 100 the time before"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := tt.want + `. Click "Find new jobs"`
			if got := tt.runs.status(t); !got.Bad || got.Text != want {
				t.Errorf("\n got %+v\nwant %q, and bad", got, want)
			}
		})
	}
}

var errNoInternet = errors.New("no internet")

func failingDownload() (Result, error) { return Result{}, errNoInternet }

func TestRecordReturnsTheErrorOfTheDownload(t *testing.T) {
	err := NewStore(testdb.New(t)).Record(context.Background(), Sync, failingDownload)
	if !errors.Is(err, errNoInternet) {
		t.Errorf("got %v, want the error of the download", err)
	}
}

func TestRecordStoresTheFailure(t *testing.T) {
	store := NewStore(testdb.New(t))
	if err := store.Record(context.Background(), Sync, failingDownload); err == nil {
		t.Fatal("the download failed")
	}
	report, err := store.Report(context.Background(), time.Now())
	if err != nil || !strings.Contains(report[0].Text, "The last try failed: no internet") {
		t.Errorf("got %v and %v", report, err)
	}
}

func TestRecordStoresASuccess(t *testing.T) {
	store := NewStore(testdb.New(t))
	if err := store.Record(context.Background(), Sync, func() (Result, error) { return Result{Found: 3}, nil }); err != nil {
		t.Fatal(err)
	}
	report, err := store.Report(context.Background(), time.Now())
	if err != nil || report[0].Found != 3 || !strings.Contains(report[0].Text, "just updated") {
		t.Errorf("got %v and %v", report, err)
	}
}

func TestIsFresh(t *testing.T) {
	tests := []struct {
		name string
		runs history
		want bool
	}{
		{"never", nil, false},
		{"exactly at the limit", history{}.worked(12*time.Hour, 100), true},
		{"older", history{}.worked(13*time.Hour, 100), false},
		{"only a failure", history{}.failed(time.Hour, "no internet"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got, err := tt.runs.save(t).IsFresh(context.Background(), Fetch, 12*time.Hour, now); err != nil || got != tt.want {
				t.Errorf("got %v and %v, want %v", got, err, tt.want)
			}
		})
	}
}

func TestRecordStoresThatTheTimeWasUp(t *testing.T) {
	store := NewStore(testdb.New(t))
	ctx, stop := context.WithCancel(context.Background())
	err := store.Record(ctx, Sync, func() (Result, error) {
		stop()
		return Result{}, ctx.Err()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	report, err := store.Report(context.Background(), time.Now())
	if err != nil || !strings.Contains(report[0].Text, "The last try failed") {
		t.Errorf("got %v and %v", report, err)
	}
}
