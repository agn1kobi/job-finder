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
func GroupOf(row Row) Group {
	result := row["result"]
	switch {
	case row["status"] == "to apply":
		return ToApply
	case row["status"] != "applied" || result == "see role rows":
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
func DaysWaiting(row Row, today time.Time) int {
	applied, err := time.Parse(time.DateOnly, row["date_applied"])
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
func ActionsFor(row Row) []Action {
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
	if row["status"] == "skip" && row["role"] != "" {
		return []Action{MarkToApply}
	}
	return nil
}

// Mark changes a row the way a button says.
func (row Row) Mark(action Action, today time.Time) error {
	if !slices.Contains(ActionsFor(row), action) {
		return fmt.Errorf("%q does not fit %s: %s", action, row["company"], row["role"])
	}
	date := today.Format(time.DateOnly)
	switch action {
	case MarkApplied:
		row["status"], row["date_applied"] = "applied", date
		row["result"], row["result_date"] = string(mail.Waiting), ""
	case MarkSkip:
		row["status"] = "skip"
	case MarkToApply:
		row["status"], row["date_applied"], row["result"], row["result_date"] = "to apply", "", "", ""
	// The date matters: isNews ignores older emails, so the mail command
	// does not undo what you decided here.
	case MarkWaiting:
		row["result"], row["result_date"] = string(mail.Waiting), date
	case MarkInterview:
		row["result"], row["result_date"] = string(mail.Interview), date
	case MarkRejected:
		row["result"], row["result_date"] = string(mail.Rejected), date
	}
	return nil
}
