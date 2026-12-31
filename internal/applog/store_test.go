package applog

import (
	"cmp"
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/testdb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func storeWith(t *testing.T, apps ...*Application) *Store {
	t.Helper()
	store := NewStore(testdb.New(t))
	err := store.Update(context.Background(), func(log *Log) error {
		log.Applications = append(log.Applications, apps...)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func loadAll(t *testing.T, store *Store) []*Application {
	t.Helper()
	log, err := store.Load(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	return log.Applications
}

func TestStoreKeepsEverything(t *testing.T) {
	full := Application{Company: "Example", Role: "Engineer, Java", FirstShown: "2026-12-01", Stage: Rejected, StageAt: "2026-12-03T14:05:06Z",
		DateApplied: "2026-12-02", Note: "https://example.com/1"}
	store := storeWith(t, &full, &Application{Company: "Other", Stage: Skipped})
	companyID, jobID := testdb.ID(1), testdb.ID(2)
	job := vacancy.Job{ID: jobID, CompanyID: companyID, Company: "New", Role: "Developer", URL: "https://example.com/2"}
	_, err := store.pool.Exec(context.Background(), `
		WITH company AS (INSERT INTO companies (id, name, kvk) VALUES ($1, 'New', '') RETURNING id)
		INSERT INTO jobs (id, company_id, role, url, location) SELECT $2, id, 'Developer', 'https://example.com/2', '' FROM company`, companyID, jobID)
	if err != nil {
		t.Fatal(err)
	}
	err = store.Update(context.Background(), func(log *Log) error {
		log.AddShown([]vacancy.Job{job}, time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []Application{
		{Company: "Example", Role: "Engineer, Java", FirstShown: "2026-12-01", Stage: Rejected, StageAt: "2026-12-03T14:05:06Z",
			DateApplied: "2026-12-02", Note: "https://example.com/1"},
		{Company: "Other", Stage: Skipped},
		{Company: "New", Role: "Developer", CompanyID: companyID, JobID: jobID, Link: "https://example.com/2", FirstShown: "2026-12-30", Stage: ToApply},
	}
	got := loadAll(t, store)
	if len(got) != len(want) {
		t.Fatalf("got %d applications, want %d", len(got), len(want))
	}
	for i := range want {
		want[i].ID = got[i].ID
		want[i].CompanyID = cmp.Or(want[i].CompanyID, got[i].CompanyID) // company_test.go checks which one
		if *got[i] != want[i] {
			t.Errorf("\n got %+v\nwant %+v", *got[i], want[i])
		}
	}
	if log := (&Log{Applications: got}); !IsSeen(job, log.Entries()) {
		t.Error("a job that was shown must count as seen")
	}
}

func TestUpdateSavesNothingWhenItFails(t *testing.T) {
	store := storeWith(t, &Application{Company: "Example", Stage: ToApply})
	mistake := errors.New("mistake")
	err := store.Update(context.Background(), func(log *Log) error {
		log.Applications[0].Stage = Applied
		return mistake
	})
	if !errors.Is(err, mistake) {
		t.Errorf("got %v, want the mistake", err)
	}
	if got := loadAll(t, store)[0].Stage; got != ToApply {
		t.Errorf("stage = %q, but nothing should be saved", got)
	}
}

func TestUpdatesDoNotUndoEachOther(t *testing.T) {
	store := storeWith(t, &Application{Company: "Example", Stage: ToApply})
	var wait sync.WaitGroup
	for range 20 {
		wait.Go(func() {
			err := store.Update(context.Background(), func(log *Log) error {
				log.Applications[0].Note += "x"
				return nil
			})
			if err != nil {
				t.Error(err)
			}
		})
	}
	wait.Wait()
	if got := len(loadAll(t, store)[0].Note); got != 20 {
		t.Errorf("%d of 20 changes were kept", got)
	}
}
