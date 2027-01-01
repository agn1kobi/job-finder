package application

import (
	"strings"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func (log *Log) add(update mail.Update) *Application {
	row := &Application{Company: update.Company, Role: update.Role, Note: "from Gmail"}
	if update.Result == mail.Waiting {
		row.appliedOn(update.Email.Date)
	}
	log.Applications = append(log.Applications, row)
	return row
}

func (row *Application) apply(update mail.Update) {
	date := update.Email.Date.Format(time.DateOnly)
	if row.Role == "" && update.Role != "" {
		row.Role = update.Role
		if update.Result == mail.Waiting && row.DateApplied == "" {
			row.appliedOn(update.Email.Date)
		}
	}
	if update.Result == mail.Waiting && isFromLinkedIn(row) && date >= linkedInFirst && date < linkedInMarked {
		row.appliedOn(update.Email.Date)
	}
	stage := stageOf(update.Result)
	row.keepWaiting(stage, update.Email.Date)
	if !isNews(row, stage, update.Email.Date) {
		return
	}
	if row.Stage == ToApply {
		row.appliedOn(update.Email.Date)
	}
	row.Stage, row.StageAt = stage, exactly(update.Email.Date)
}

func (row *Application) keepWaiting(stage Stage, sent time.Time) {
	if row.isWaiting() && (stage == Applied || stage == row.Stage) {
		row.StageAt = max(row.StageAt, exactly(sent))
	}
}

func dayOf(moment string) string {
	day, _, _ := strings.Cut(moment, "T")
	return day
}

func exactly(moment time.Time) string {
	return moment.UTC().Format("2006-01-02T15:04:05Z")
}

// Applications made on LinkedIn from the middle of November were all marked as
// applied on one day in December, so their date_applied is the day of the click.
const (
	linkedInMarked = "2026-12-29"
	linkedInFirst  = "2026-11-15"
)

func isFromLinkedIn(row *Application) bool {
	return row.DateApplied == linkedInMarked && !strings.HasPrefix(row.Note, "from Gmail")
}

func earliestApplied(row *Application) string {
	if isFromLinkedIn(row) {
		return linkedInFirst
	}
	return row.DateApplied
}

func isNews(row *Application, stage Stage, sent time.Time) bool {
	switch {
	case stage == row.Stage || exactly(sent) < row.StageAt:
		return false
	case row.Stage == Rejected && exactly(sent) == row.StageAt:
		return false
	case stage != Applied:
		return sent.Format(time.DateOnly) >= earliestApplied(row)
	}
	// A confirmation only starts an application, or a new one after a rejection.
	return row.Stage == "" || row.Stage == ToApply || row.Stage == Rejected && dayOf(exactly(sent)) > dayOf(row.StageAt)
}
