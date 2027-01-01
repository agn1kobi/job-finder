package application

import (
	"errors"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

// logWithDuplicate has job 2 as a duplicate of job 1 under another title, and job 3 apart.
func logWithDuplicate() *Log {
	return &Log{Applications: []*Application{
		{ID: "1", Company: "Example", Role: "Python Developer", Stage: Applied, DateApplied: "2026-12-01"},
		{ID: "2", Company: "Example", Role: "Platform Tester", Stage: ToApply, OriginalID: "1"},
		{ID: "3", Company: "Other", Role: "Data Engineer", Stage: ToApply},
	}}
}

func TestMarkDuplicatePointsToTheOriginal(t *testing.T) {
	for name, chosen := range map[string]string{"the original": "1", "another duplicate": "2"} {
		t.Run(name, func(t *testing.T) {
			log := logWithDuplicate()
			if original, err := log.MarkDuplicate("3", chosen); err != nil || original.ID != "1" || log.Applications[2].OriginalID != "1" {
				t.Errorf("got %+v and %v", original, err)
			}
		})
	}
}

func TestMarkDuplicateTakesItsOwnDuplicatesAlong(t *testing.T) {
	log := logWithDuplicate()
	if _, err := log.MarkDuplicate("1", "3"); err != nil || len(log.DuplicatesOf("3")) != 2 {
		t.Errorf("got %d duplicates and %v", len(log.DuplicatesOf("3")), err)
	}
}

func TestMarkDuplicateIsRefused(t *testing.T) {
	for name, tt := range map[string]struct {
		id, original string
		want         error
	}{
		"of itself":             {"1", "1", ErrSameApplication},
		"of its own duplicate":  {"1", "2", ErrSameApplication},
		"of an unknown one":     {"1", "9", ErrNotFound},
		"an unknown one itself": {"9", "1", ErrNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			if _, err := logWithDuplicate().MarkDuplicate(tt.id, tt.original); !errors.Is(err, tt.want) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestUnmarkDuplicate(t *testing.T) {
	log := logWithDuplicate()
	if err := log.UnmarkDuplicate("2"); err != nil || log.Applications[1].IsDuplicate() {
		t.Errorf("got %+v and %v", log.Applications[1], err)
	}
}

func TestUnmarkAnUnknownDuplicate(t *testing.T) {
	if err := logWithDuplicate().UnmarkDuplicate("9"); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestADuplicateIsNotSuggestedAgain(t *testing.T) {
	jobs := []vacancy.Job{job("Example", "Platform Tester", 1)}
	if got := PickJobs(jobs, logWithDuplicate().Entries(), 15); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestADuplicateCannotChangeStage(t *testing.T) {
	var refused *StageError
	if err := logWithDuplicate().Applications[1].MoveTo(Applied, time.Now()); !errors.As(err, &refused) {
		t.Errorf("got %v", err)
	}
}

func TestEmailsAboutADuplicateGoToTheOriginal(t *testing.T) {
	for name, update := range map[string]mail.Update{
		"with the title of the duplicate": {Company: "Example", Role: "Platform Tester"},
		"without a title":                 {Company: "Example"},
		"that you put at the duplicate":   {ChosenID: "2"},
	} {
		t.Run(name, func(t *testing.T) {
			if row, unsure := logWithDuplicate().ApplicationOf(update); row == nil || row.ID != "1" || unsure {
				t.Errorf("got %+v, unsure %v", row, unsure)
			}
		})
	}
}

func TestEmailsForgetADuplicateOfASkippedJob(t *testing.T) {
	log := logWithDuplicate()
	log.Applications[0].Stage = Skipped
	if row, _ := log.ApplicationOf(mail.Update{Company: "Example", Role: "Platform Tester"}); row != nil {
		t.Errorf("got %+v", row)
	}
}

func TestAnEmailPlacedAtADuplicateCountsForTheOriginal(t *testing.T) {
	if row, err := logWithDuplicate().Place(emailOn(20, mail.Rejected), "2"); err != nil || row.ID != "1" || row.Stage != Rejected {
		t.Errorf("got %+v and %v", row, err)
	}
}

func TestAtCompanyLeavesOutDuplicates(t *testing.T) {
	if got := logWithDuplicate().AtCompany("Example"); len(got) != 1 || got[0].ID != "1" {
		t.Errorf("got %d", len(got))
	}
}
