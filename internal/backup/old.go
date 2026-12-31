package backup

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"time"
)

// nameLayout is the name of a backup: the moment it was made.
const nameLayout = "2006-01-02T15-04-05.dump"

// How many backups to keep. They count days, weeks and months that have a
// backup, so a long holiday does not remove anything.
const (
	keepDays   = 7
	keepWeeks  = 5
	keepMonths = 12
)

// removeOld deletes the backups that toKeep does not mention. Files with
// another name are not ours, so they stay.
func removeOld(folder string) error {
	files, err := os.ReadDir(folder)
	if err != nil {
		return err
	}
	var made []time.Time
	for _, file := range files {
		if moment, err := time.Parse(nameLayout, file.Name()); err == nil {
			made = append(made, moment)
		}
	}
	keep := toKeep(made)
	for _, moment := range made {
		if keep[moment] {
			continue
		}
		if err := os.Remove(filepath.Join(folder, moment.Format(nameLayout))); err != nil {
			return err
		}
	}
	return nil
}

// toKeep picks the newest backup of each of the last days, weeks and months.
func toKeep(made []time.Time) map[time.Time]bool {
	newestFirst := slices.SortedFunc(slices.Values(made), func(a, b time.Time) int { return b.Compare(a) })
	keep := map[time.Time]bool{}
	pick := func(limit int, period func(time.Time) string) {
		seen := map[string]bool{}
		for _, moment := range newestFirst {
			if name := period(moment); !seen[name] && len(seen) < limit {
				seen[name] = true
				keep[moment] = true
			}
		}
	}
	pick(keepDays, func(t time.Time) string { return t.Format(time.DateOnly) })
	pick(keepWeeks, func(t time.Time) string {
		year, week := t.ISOWeek()
		return fmt.Sprint(year, "-", week)
	})
	pick(keepMonths, func(t time.Time) string { return t.Format("2006-01") })
	return keep
}
