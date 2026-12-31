package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

var errNoInternet = errors.New("no internet")

func failingDownload() (health.Result, error) { return health.Result{}, errNoInternet }

func TestRecordReturnsTheErrorOfTheDownload(t *testing.T) {
	err := NewRuns(testdb.New(t)).Record(context.Background(), health.Sync, failingDownload)
	if !errors.Is(err, errNoInternet) {
		t.Errorf("got %v, want the error of the download", err)
	}
}

func TestRecordStoresTheFailure(t *testing.T) {
	store := NewRuns(testdb.New(t))
	if err := store.Record(context.Background(), health.Sync, failingDownload); err == nil {
		t.Fatal("the download failed")
	}
	last, err := store.History(context.Background(), health.Sync)
	if err != nil || len(last.Last) != 1 || last.Last[0].Problem != "no internet" || len(last.Worked) != 0 {
		t.Errorf("got %+v and %v", last, err)
	}
}

func TestRecordStoresASuccess(t *testing.T) {
	store := NewRuns(testdb.New(t))
	if err := store.Record(context.Background(), health.Sync, func() (health.Result, error) { return health.Result{Found: 3}, nil }); err != nil {
		t.Fatal(err)
	}
	last, err := store.History(context.Background(), health.Sync)
	if err != nil || len(last.Worked) != 1 || last.Worked[0].Found != 3 || time.Since(last.Worked[0].FinishedAt) > time.Minute {
		t.Errorf("got %+v and %v", last, err)
	}
}

func TestRecordStoresThatTheTimeWasUp(t *testing.T) {
	store := NewRuns(testdb.New(t))
	ctx, stop := context.WithCancel(context.Background())
	err := store.Record(ctx, health.Sync, func() (health.Result, error) {
		stop()
		return health.Result{}, ctx.Err()
	})
	if !errors.Is(err, context.Canceled) {
		t.Fatal(err)
	}
	last, err := store.History(context.Background(), health.Sync)
	if err != nil || len(last.Last) != 1 || last.Last[0].Problem == "" {
		t.Errorf("got %+v and %v", last, err)
	}
}

func TestHistoryHasTheLastTryAndTheLastTwoThatWorked(t *testing.T) {
	store := NewRuns(testdb.New(t))
	for _, sql := range []string{"(1, '')", "(2, '')", "(3, '')", "(4, 'no internet')"} {
		_, err := store.pool.Exec(context.Background(), `INSERT INTO runs (command, started_at, finished_at, failed, found, problem)
			SELECT 'fetch', now(), now(), 0, * FROM (VALUES `+sql+`) AS one`)
		if err != nil {
			t.Fatal(err)
		}
	}
	got, err := store.History(context.Background(), health.Fetch)
	if err != nil || len(got.Last) != 1 || got.Last[0].Found != 4 || len(got.Worked) != 2 || got.Worked[0].Found != 3 || got.Worked[1].Found != 2 {
		t.Errorf("got %+v and %v", got, err)
	}
}
