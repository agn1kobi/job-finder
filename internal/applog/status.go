package applog

import (
	"fmt"
	"slices"
	"strings"
	"time"

	"github.com/agn1kobi/job-finder/internal/mail"
)

// Group is where an application stands. The log has many results, some typed
// by hand, and the page sorts them into these few groups.
type Group string

const (
	ToApply    Group = "to apply"
	NoAnswer   Group = "waiting"
	InProgress Group = "in progress"
	Closed     Group = "closed"
	NotApplied Group = "not applying" // skipped, excluded, or a note about a company
)

// GroupOf puts a row of the log in its group.
func GroupOf(row *Application) Group {
	result := row.Result
	switch {
	case row.Status == "to apply":
		return ToApply
	case row.Status != "applied" || result == "see role rows":
		return NotApplied
	case result == "" || result == "waiting" || result == "no email found":
		return NoAnswer
	case strings.HasPrefix(result, string(mail.Rejected)) || result == "vacancy closed" || result == "not a sponsor":
		return Closed
	}
	return InProgress // interviewing, on hold, and anything typed by hand
}

// DaysWaiting is how long ago you applied, or -1 when you are not waiting for
// an answer or the log does not say when you applied.
func DaysWaiting(row *Application, today time.Time) int {
	applied, err := time.Parse(time.DateOnly, row.DateApplied)
	if err != nil || GroupOf(row) != NoAnswer {
		return -1
	}
	// Compare dates in UTC, or a change to summer time makes a day too short.
	date, _ := time.Parse(time.DateOnly, today.Format(time.DateOnly))
	return int(date.Sub(applied).Hours() / 24)
}

// Action is a button on the page.
type Action string

const (
	MarkApplied   Action = "Applied"
	MarkSkip      Action = "Skip"
	MarkToApply   Action = "Not applied"
	MarkWaiting   Action = "Waiting"
	MarkInterview Action = "Interviewing"
	MarkRejected  Action = "Rejected"
)

// ActionsFor returns the buttons that make sense for a row.
func ActionsFor(row *Application) []Action {
	switch GroupOf(row) {
	case ToApply:
		return []Action{MarkApplied, MarkSkip}
	case NoAnswer:
		return []Action{MarkInterview, MarkRejected, MarkToApply}
	case InProgress:
		return []Action{MarkWaiting, MarkRejected}
	case Closed:
		return []Action{MarkWaiting, MarkInterview}
	}
	if row.Status == "skip" && row.Role != "" {
		return []Action{MarkToApply}
	}
	return nil
}

// Mark changes a row the way a button says.
func (row *Application) Mark(action Action, today time.Time) error {
	if !slices.Contains(ActionsFor(row), action) {
		return fmt.Errorf("%q does not fit %s: %s", action, row.Company, row.Role)
	}
	date := today.Format(time.DateOnly)
	switch action {
	case MarkApplied:
		row.Status, row.DateApplied = "applied", date
		row.Result, row.ResultDate, row.ResultAt = string(mail.Waiting), "", ""
	case MarkSkip:
		row.Status = "skip"
	case MarkToApply:
		*row = Application{ID: row.ID, Company: row.Company, Role: row.Role, KvK: row.KvK, FirstShown: row.FirstShown, Note: row.Note, Status: "to apply"}
	// The time matters: isNews ignores older emails, so the mail command
	// does not undo what you decided here.
	case MarkWaiting:
		row.setResult(mail.Waiting, today)
	case MarkInterview:
		row.setResult(mail.Interview, today)
	case MarkRejected:
		row.setResult(mail.Rejected, today)
	}
	return nil
}
