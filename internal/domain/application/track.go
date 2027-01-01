package application

import (
	"errors"
	"slices"
	"strings"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

type Change struct {
	Before  Application
	After   *Application
	Updates []mail.Update
}

func (c *Change) IsNew() bool { return c.Before == Application{} }

func (log *Log) Apply(updates []mail.Update) (changes []*Change, unclear []mail.Update) {
	updates = slices.Clone(updates)
	slices.SortStableFunc(updates, func(a, b mail.Update) int { return a.Email.Date.Compare(b.Email.Date) })

	changeOf := map[*Application]*Change{}
	for _, update := range updates {
		row, unsure := log.ApplicationOf(update)
		if unsure {
			unclear = append(unclear, update)
			continue
		}
		var before Application
		if row == nil {
			row = log.add(update)
		} else {
			before = *row
		}
		row.apply(update)
		if *row == before {
			continue
		}
		change := changeOf[row]
		if change == nil {
			change = &Change{Before: before, After: row}
			changeOf[row] = change
			changes = append(changes, change)
		}
		change.Updates = append(change.Updates, update)
	}
	return changes, unclear
}

var ErrNothingToChange = errors.New("these emails change nothing anymore")

// Accept is for the emails of one proposal, so they must change exactly one application.
func (log *Log) Accept(updates []mail.Update) (*Application, error) {
	changes, _ := log.Apply(updates)
	if len(changes) != 1 {
		return nil, ErrNothingToChange
	}
	return changes[0].After, nil
}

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
	if !isNews(row, stage, update.Email.Date) {
		return
	}
	if row.Stage == ToApply {
		row.appliedOn(update.Email.Date)
	}
	row.Stage, row.StageAt = stage, exactly(update.Email.Date)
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
	case stage != Applied:
		return sent.Format(time.DateOnly) >= earliestApplied(row)
	}
	// A confirmation only starts an application, or a new one after a rejection.
	return row.Stage == "" || row.Stage == ToApply || row.Stage == Rejected && dayOf(exactly(sent)) > dayOf(row.StageAt)
}
