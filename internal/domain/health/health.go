// Package health notices when data gets old or strange. Websites change without telling us,
// and without this, jobs would silently stop to appear.
package health

import (
	"fmt"
	"strings"
	"time"
)

type Command string

const (
	Sync     Command = "sync"
	Fetch    Command = "fetch"
	Register Command = "register"
	Backup   Command = "backup"
)

var Commands = []Command{Sync, Fetch, Register, Backup}

type Result struct {
	Found  int
	Failed int
}

type Run struct {
	FinishedAt time.Time
	Found      int
	Failed     int
	Problem    string
}

// History has the last try, and the last two that worked, newest first.
type History struct {
	Last   []Run
	Worked []Run
}

func (h History) IsFresh(maxAge time.Duration, now time.Time) bool {
	return len(h.Worked) > 0 && now.Sub(h.Worked[0].FinishedAt) <= maxAge
}

const day = 24 * time.Hour

var checks = []struct {
	command   Command
	name      string
	maxAge    time.Duration
	canShrink bool
	advice    string
}{
	{Sync, "Email", 3 * day, true, `Click "Check email"`},
	{Fetch, "Jobs", 7 * day, false, `Click "Find new jobs"`},
	{Register, "Sponsor register", 31 * day, false, `Click "Download the register" on the Companies page`},
	{Backup, "Backup", 7 * day, false, `Click "Make a backup"`},
}

type Status struct {
	Text   string
	Bad    bool
	Found  int
	Failed int
}

func Report(histories map[Command]History, now time.Time) []Status {
	var report []Status
	for _, check := range checks {
		history := histories[check.command]
		problems := problemsOf(history, check.maxAge, check.canShrink, now)
		text := check.name + ": " + strings.Join(append([]string{age(history.Worked, now)}, problems...), ". ")
		bad := len(history.Worked) == 0 || len(problems) > 0
		if bad {
			text += ". " + check.advice
		}
		status := Status{Text: text, Bad: bad}
		if len(history.Worked) > 0 {
			status.Found, status.Failed = history.Worked[0].Found, history.Worked[0].Failed
		}
		report = append(report, status)
	}
	return report
}

func problemsOf(history History, maxAge time.Duration, canShrink bool, now time.Time) []string {
	last, worked := history.Last, history.Worked
	var problems []string
	if len(last) > 0 && last[0].Problem != "" {
		problems = append(problems, "The last try failed: "+last[0].Problem)
	}
	if len(worked) > 0 && now.Sub(worked[0].FinishedAt) > maxAge {
		problems = append(problems, "This is too old")
	}
	if !canShrink && len(worked) == 2 && worked[0].Found*2 < worked[1].Found {
		problems = append(problems, fmt.Sprintf("It found only %d, and %d the time before", worked[0].Found, worked[1].Found))
	}
	return problems
}

func age(worked []Run, now time.Time) string {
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
