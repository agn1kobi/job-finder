package health

import (
	"context"
	"fmt"
	"strings"
	"time"
)

const day = 24 * time.Hour

// checks says how old the data of each command may get.
var checks = []struct {
	command   Command
	name      string
	maxAge    time.Duration
	canShrink bool // finding much less than last time is normal
}{
	{Sync, "Email", day, true}, // most of the time there is little new
	{Fetch, "Jobs", 2 * day, false},
	{Register, "Sponsor register", 31 * day, false},
	{Backup, "Backup", 2 * day, false}, // fewer rows than before means that data is gone
}

// Status is one line about the data. Bad means that you should look at it.
type Status struct {
	Text   string
	Bad    bool
	Found  int // by the last run that worked
	Failed int // pages that this run could not read
}

// Report returns a line for each kind of data.
func (s *Store) Report(ctx context.Context, now time.Time) ([]Status, error) {
	var report []Status
	for _, check := range checks {
		last, worked, err := s.history(ctx, check.command)
		if err != nil {
			return nil, err
		}
		problems := problemsOf(last, worked, check.maxAge, check.canShrink, now)
		text := check.name + ": " + strings.Join(append([]string{age(worked, now)}, problems...), ". ")
		bad := len(worked) == 0 || len(problems) > 0
		if bad {
			text += fmt.Sprintf(". Run the %s command", check.command)
		}
		status := Status{Text: text, Bad: bad}
		if len(worked) > 0 {
			status.Found, status.Failed = worked[0].Found, worked[0].Failed
		}
		report = append(report, status)
	}
	return report, nil
}

func problemsOf(last, worked []run, maxAge time.Duration, canShrink bool, now time.Time) []string {
	var problems []string
	if len(last) > 0 && last[0].Problem != "" {
		problems = append(problems, "The last try failed: "+last[0].Problem)
	}
	if len(worked) > 0 && now.Sub(worked[0].FinishedAt) > maxAge {
		problems = append(problems, "This is too old")
	}
	// Less than half usually means that something broke, not that there is less.
	if !canShrink && len(worked) == 2 && worked[0].Found*2 < worked[1].Found {
		problems = append(problems, fmt.Sprintf("It found only %d, and %d the time before", worked[0].Found, worked[1].Found))
	}
	return problems
}

// age says when the command last worked.
func age(worked []run, now time.Time) string {
	if len(worked) == 0 {
		return "never"
	}
	return ageOf(worked[0].FinishedAt, now)
}

func ageOf(moment, now time.Time) string {
	switch old := now.Sub(moment); {
	case old < time.Hour:
		return "just updated"
	case old < 2*time.Hour:
		return "updated an hour ago"
	case old < 2*day:
		return fmt.Sprintf("updated %d hours ago", int(old.Hours()))
	default:
		return fmt.Sprintf("updated %d days ago", int(old/day))
	}
}
