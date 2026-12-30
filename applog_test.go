package main

import (
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestLogKeepsEverythingWhenSaved(t *testing.T) {
	log, err := ReadLog(strings.NewReader("no,company,role,extra\n7,Example,\"Engineer, Java\",keep me\n,Other,,\n"))
	if err != nil {
		t.Fatal(err)
	}
	job := Job{Company: "New", KvK: "08013836", Role: "Developer", URL: "https://example.com/1"}
	numbers := log.AddShown([]Job{job}, time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC))
	if !slices.Equal(numbers, []int{8}) {
		t.Errorf("numbers = %v, want [8]", numbers)
	}

	path := filepath.Join(t.TempDir(), "data", "log.csv")
	if err := log.Save(path); err != nil {
		t.Fatal(err)
	}
	again, err := OpenLog(path)
	if err != nil {
		t.Fatal(err)
	}
	if len(again.Rows) != 3 {
		t.Fatalf("got %d rows, want 3", len(again.Rows))
	}
	if first := again.Rows[0]; first["extra"] != "keep me" || first["role"] != "Engineer, Java" {
		t.Errorf("first row changed: %v", first)
	}
	if last := again.Rows[2]; last["no"] != "8" || last["status"] != "to apply" || last["kvk"] != "08013836" || last["first_shown"] != "2026-12-30" {
		t.Errorf("new row = %v", last)
	}
	if !IsSeen(job, again.Entries()) {
		t.Error("a job that was shown must count as seen")
	}
}

func TestOpenLogWithoutFile(t *testing.T) {
	log, err := OpenLog(filepath.Join(t.TempDir(), "none.csv"))
	if err != nil || len(log.Rows) != 0 {
		t.Errorf("got %v and %v, want an empty log", log, err)
	}
}
