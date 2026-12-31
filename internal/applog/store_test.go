package applog

import (
	"context"
	"errors"
	"sync"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/testdb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

// storeWith returns a store in an empty database, with these applications.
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
	full := Application{Company: "Example", Role: "Engineer, Java", KvK: "08013836", FirstShown: "2026-12-01", Status: "applied",
		DateApplied: "2026-12-02", Note: "https://example.com/1", Result: "rejected", ResultDate: "2026-12-03", ResultAt: "2026-12-03T14:05:06Z"}
	store := storeWith(t, &full, &Application{Company: "Other", Status: "exclude"}) // almost everything empty
	job := vacancy.Job{Company: "New", KvK: "1", Role: "Developer", URL: "https://example.com/2"}
	err := store.Update(context.Background(), func(log *Log) error {
		log.AddShown([]vacancy.Job{job}, time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC))
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	want := []Application{
		{ID: 1, Company: "Example", Role: "Engineer, Java", KvK: "08013836", FirstShown: "2026-12-01", Status: "applied",
			DateApplied: "2026-12-02", Note: "https://example.com/1", Result: "rejected", ResultDate: "2026-12-03", ResultAt: "2026-12-03T14:05:06Z"},
		{ID: 2, Company: "Other", Status: "exclude"},
		{ID: 3, Company: "New", Role: "Developer", KvK: "1", FirstShown: "2026-12-30", Status: "to apply", Note: "https://example.com/2"},
	}
	got := loadAll(t, store)
	if len(got) != len(want) {
		t.Fatalf("got %d applications, want %d", len(got), len(want))
	}
	for i := range want {
		if *got[i] != want[i] {
			t.Errorf("\n got %+v\nwant %+v", *got[i], want[i])
		}
	}
	if log := (&Log{Applications: got}); !IsSeen(job, log.Entries()) {
		t.Error("a job that was shown must count as seen")
	}
}

func TestUpdateSavesNothingWhenItFails(t *testing.T) {
	store := storeWith(t, &Application{Company: "Example", Status: "to apply"})
	mistake := errors.New("mistake")
	err := store.Update(context.Background(), func(log *Log) error {
		log.Applications[0].Status = "applied"
		return mistake
	})
	if !errors.Is(err, mistake) {
		t.Errorf("got %v, want the mistake", err)
	}
	if got := loadAll(t, store)[0].Status; got != "to apply" {
		t.Errorf("status = %q, but nothing should be saved", got)
	}
}

// The page and a command can change the log at the same moment. Each change
// here depends on the one before, so a lost one shows.
func TestUpdatesDoNotUndoEachOther(t *testing.T) {
	store := storeWith(t, &Application{Company: "Example", Status: "to apply"})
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
