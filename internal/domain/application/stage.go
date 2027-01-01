package application

import (
	"fmt"
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

type Stage string

const (
	ToApply    Stage = "to apply"
	Applied    Stage = "applied"
	InProgress Stage = "in progress"
	Rejected   Stage = "rejected"
	Closed     Stage = "closed"
	Skipped    Stage = "skipped"
)

var Stages = []Stage{ToApply, Applied, InProgress, Rejected, Closed, Skipped}

var nextStages = map[Stage][]Stage{
	ToApply:    {Applied, Skipped},
	Applied:    {InProgress, Rejected, ToApply},
	InProgress: {Applied, Rejected},
	Rejected:   {Applied, InProgress},
	Closed:     {Applied, InProgress},
	Skipped:    {ToApply},
}

func (row *Application) NextStages() []Stage {
	if row.IsDuplicate() {
		return nil
	}
	return nextStages[row.Stage]
}

type StageError struct {
	Application Application
	To          Stage
}

func (e *StageError) Error() string {
	return fmt.Sprintf("%s: %s cannot go from %q to %q", e.Application.Company, e.Application.Role, e.Application.Stage, e.To)
}

func (row *Application) MoveTo(stage Stage, now time.Time) error {
	if !slices.Contains(row.NextStages(), stage) {
		return &StageError{*row, stage}
	}
	switch {
	case stage == ToApply:
		row.DateApplied, row.AppliedAt, row.StageAt = "", "", ""
	case stage == Applied && row.Stage == ToApply:
		row.appliedOn(now)
		row.StageAt = ""
	default:
		// Older emails do not count, so this stops an email from undoing your click.
		row.StageAt = exactly(now)
	}
	row.Stage = stage
	return nil
}

func (row *Application) appliedOn(moment time.Time) {
	row.DateApplied, row.AppliedAt = moment.Format(time.DateOnly), exactly(moment)
}

func DaysWaiting(row *Application, today time.Time) int {
	since, err := time.Parse(time.DateOnly, waitingSince(row))
	if err != nil {
		return -1
	}
	// In UTC, because a change to summer time makes a day too short.
	date, _ := time.Parse(time.DateOnly, today.Format(time.DateOnly))
	return int(date.Sub(since).Hours() / 24)
}

func waitingSince(row *Application) string {
	if !row.isWaiting() {
		return ""
	}
	return dayOf(row.lastNews())
}

func (row *Application) isWaiting() bool { return row.Stage == Applied || row.Stage == InProgress }

// lastNews is from when you applied, or later when the company wrote or you changed the stage.
func (row *Application) lastNews() string {
	if row.Stage == InProgress && row.StageAt != "" {
		return row.StageAt
	}
	news := max(row.StageAt, row.AppliedAt)
	if dayOf(news) < row.DateApplied {
		return row.DateApplied + "T00:00:00Z"
	}
	return news
}

const longWait = 30

func (row *Application) WaitsLong(today time.Time) bool {
	return DaysWaiting(row, today) >= longWait
}

// RejectSilent keeps the moment of the last news. An email that you place later can then still bring the
// application back, and the emails that were already read cannot.
func (log *Log) RejectSilent(today time.Time) {
	for _, row := range log.Applications {
		if !row.IsDuplicate() && row.WaitsLong(today) {
			row.Stage, row.StageAt = Rejected, row.lastNews()
		}
	}
}

func stageOf(result mail.Result) Stage {
	switch result {
	case mail.Interview:
		return InProgress
	case mail.Rejected:
		return Rejected
	}
	return Applied
}
