package backup

import (
	"os"
	"path/filepath"
	"testing"
	"time"
)

func TestToKeep(t *testing.T) {
	// Two backups a day for two years.
	var made []time.Time
	last := time.Date(2026, 12, 30, 20, 0, 0, 0, time.UTC)
	for hours := 0; hours < 2*365*24; hours += 12 {
		made = append(made, last.Add(-time.Duration(hours)*time.Hour))
	}
	keep := toKeep(made)
	tests := []struct {
		moment string
		want   bool
	}{
		{"2026-12-30T20-00-00.dump", true},  // the newest
		{"2026-12-30T08-00-00.dump", false}, // the same day, but older
		{"2026-12-24T20-00-00.dump", true},  // seven days, today included
		{"2026-12-23T20-00-00.dump", false}, // between the days and the weeks
		{"2026-12-20T20-00-00.dump", true},  // the last day of an earlier week
		{"2026-06-30T20-00-00.dump", true},  // the last day of a month
		{"2026-06-29T20-00-00.dump", false},
		{"2025-12-31T20-00-00.dump", false}, // the 13th month
	}
	for _, tt := range tests {
		moment, err := time.Parse(nameLayout, tt.moment)
		if err != nil {
			t.Fatal(err)
		}
		if keep[moment] != tt.want {
			t.Errorf("keep %s = %v, want %v", tt.moment, keep[moment], tt.want)
		}
	}
}

func TestAfterAHolidayTheOldBackupsStay(t *testing.T) {
	old, now := time.Date(2026, 3, 1, 0, 0, 0, 0, time.UTC), time.Date(2026, 12, 30, 0, 0, 0, 0, time.UTC)
	if keep := toKeep([]time.Time{old, now}); !keep[old] || !keep[now] {
		t.Errorf("keep = %v, want both", keep)
	}
}

func TestRemoveOldLeavesOtherFiles(t *testing.T) {
	folder := t.TempDir()
	for _, name := range []string{"2026-12-30T08-00-00.dump", "2026-12-30T20-00-00.dump", "my own.dump"} {
		if err := os.WriteFile(filepath.Join(folder, name), nil, 0o600); err != nil {
			t.Fatal(err)
		}
	}
	if err := removeOld(folder); err != nil {
		t.Fatal(err)
	}
	left, err := filepath.Glob(filepath.Join(folder, "*"))
	if err != nil || len(left) != 2 || filepath.Base(left[0]) != "2026-12-30T20-00-00.dump" || filepath.Base(left[1]) != "my own.dump" {
		t.Errorf("left = %v and %v", left, err)
	}
}
