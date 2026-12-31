package application

import (
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

func logWithOtherName() *Log {
	return &Log{
		Applications: []*Application{{ID: "1", Company: "Voorbeeld B.V.", CompanyID: "7", Role: "Tester", Stage: Applied}},
		OtherNames:   map[string][]string{"7": {"Example"}},
	}
}

func TestAnEmailCanUseAnotherNameOfTheCompany(t *testing.T) {
	for _, name := range []string{"Voorbeeld", "Example"} {
		t.Run(name, func(t *testing.T) {
			if row, _ := logWithOtherName().ApplicationOf(mail.Update{Company: name, Role: "Tester"}); row == nil {
				t.Error("found no application")
			}
		})
	}
}

func TestAJobIsSeenUnderAnotherNameOfTheCompany(t *testing.T) {
	if !IsSeen(vacancy.Job{Company: "Example", Role: "Tester"}, logWithOtherName().Entries()) {
		t.Error("the job would be suggested again")
	}
}
