package repository

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/work"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func startTask(t *testing.T, store *Tasks, kind work.Kind, wantNew bool) work.Task {
	t.Helper()
	task, isNew, err := store.Start(context.Background(), kind, "")
	if err != nil || isNew != wantNew {
		t.Fatalf("got new %v and %v", isNew, err)
	}
	return task
}

func TestASecondStartGivesTheRunningTask(t *testing.T) {
	store := NewTasks(testdb.New(t))
	first := startTask(t, store, work.Email, true)
	if second := startTask(t, store, work.Email, false); second.ID != first.ID {
		t.Errorf("got %s and %s", first.ID, second.ID)
	}
}

func TestAStartAfterTheEndIsNew(t *testing.T) {
	store := NewTasks(testdb.New(t))
	task := startTask(t, store, work.Email, true)
	task.Finish(time.Now())
	if err := store.Save(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	startTask(t, store, work.Email, true)
}

func TestATaskIsSaved(t *testing.T) {
	store := NewTasks(testdb.New(t))
	task := startTask(t, store, work.Jobs, true)
	task.Part, task.Tries, task.Done, task.Total, task.Found, task.Problem = 1, 2, 3, 4, 5, "down"
	if err := store.Save(context.Background(), task); err != nil {
		t.Fatal(err)
	}
	got, err := store.Find(context.Background(), task.ID)
	got.TouchedAt = task.TouchedAt
	if err != nil || got != task {
		t.Errorf("\n got %+v and %v\nwant %+v", got, err, task)
	}
}

func TestAnUnknownTask(t *testing.T) {
	if _, err := NewTasks(testdb.New(t)).Find(context.Background(), "none"); !errors.Is(err, work.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestLatestHasOneOfEachKind(t *testing.T) {
	store := NewTasks(testdb.New(t))
	startTask(t, store, work.Email, true)
	startTask(t, store, work.Jobs, true)
	if got, err := store.Latest(context.Background()); err != nil || len(got) != 2 {
		t.Errorf("got %v and %v", got, err)
	}
}
