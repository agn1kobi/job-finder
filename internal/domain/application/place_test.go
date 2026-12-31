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
