package application

import (
	"errors"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func TestAnEmailGoesToTheChosenApplication(t *testing.T) {
	log := logToSearch()
	log.Applications[2].ID = "chosen"
	update := emailOn(20, mail.Rejected)
	update.ChosenID = "chosen"
	if row, unsure := log.ApplicationOf(update); row != log.Applications[2] || unsure {
		t.Errorf("got %+v, unsure %v", row, unsure)
	}
}

func TestPlaceCountsWhatTheEmailSays(t *testing.T) {
	log := &Log{Applications: []*Application{{ID: "1", Company: "Other", Role: "Developer", Stage: Applied, DateApplied: "2026-12-01"}}}
	if row, err := log.Place(emailOn(20, mail.Rejected), "1"); err != nil || row.Stage != Rejected {
		t.Errorf("got %+v and %v", row, err)
	}
}

func TestPlaceAtAnUnknownApplication(t *testing.T) {
	if _, err := (&Log{}).Place(emailOn(20, mail.Rejected), "1"); !errors.Is(err, ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestAddFromAnEmailUsesWhatYouTyped(t *testing.T) {
	row, err := (&Log{}).AddFrom(emailOn(20, mail.Waiting), " Bakery ", "Cook")
	if err != nil || row.Company != "Bakery" || row.Role != "Cook" || row.Stage != Applied || row.DateApplied != "2026-12-20" {
		t.Errorf("got %+v and %v", row, err)
	}
}

func TestAddFromAnEmailNeedsACompany(t *testing.T) {
	if _, err := (&Log{}).AddFrom(emailOn(20, mail.Waiting), " ", "Cook"); !errors.Is(err, ErrNoCompany) {
		t.Errorf("got %v", err)
	}
}

// afterMoving has a rejection that was at the wrong application, and moves it to the other one.
func afterMoving(t *testing.T, change func(wrong *Application)) (wrong, right *Application) {
	t.Helper()
	wrong = &Application{ID: "wrong", Company: "Example", Role: "Tester", Stage: Applied, DateApplied: "2026-12-01", AppliedAt: "2026-12-01T09:00:00Z"}
	right = &Application{ID: "right", Company: "Example", Role: "Cook", Stage: Applied, DateApplied: "2026-12-01"}
	update := emailOn(20, mail.Rejected)
	wrong.apply(update)
	change(wrong)
	update.EarlierID = "wrong"
	if _, err := (&Log{Applications: []*Application{wrong, right}}).Place(update, "right"); err != nil {
		t.Fatal(err)
	}
	return wrong, right
}

func TestMovingAnEmailTakesBackWhatItChanged(t *testing.T) {
	wrong, right := afterMoving(t, func(*Application) {})
	if wrong.Stage != Applied || wrong.StageAt != wrong.AppliedAt || right.Stage != Rejected {
		t.Errorf("got %+v and %+v", wrong, right)
	}
}

func TestMovingAnEmailKeepsYourLaterClick(t *testing.T) {
	wrong, _ := afterMoving(t, func(wrong *Application) { wrong.Stage, wrong.StageAt = InProgress, "2026-12-21T09:00:00Z" })
	if wrong.Stage != InProgress {
		t.Errorf("got %q", wrong.Stage)
	}
}

func TestPlacingAnEmailWhereItIsKeepsItsStage(t *testing.T) {
	row := &Application{ID: "1", Stage: Applied}
	update := emailOn(20, mail.Rejected)
	row.apply(update)
	update.EarlierID = "1"
	if _, err := (&Log{Applications: []*Application{row}}).Place(update, "1"); err != nil || row.Stage != Rejected {
		t.Errorf("got %+v and %v", row, err)
	}
}
