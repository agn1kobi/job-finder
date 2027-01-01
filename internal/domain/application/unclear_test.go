package application

import (
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

// at is an application at Example, made on a day in December.
func at(id, role string, day int, stage Stage) *Application {
	return &Application{ID: id, Company: "Example", Role: role, Stage: stage, DateApplied: time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC).Format(time.DateOnly)}
}

func from(company string, day int, result mail.Result, body string) mail.Update {
	return mail.Update{Company: company, Result: result, Email: mail.Email{Body: body, Date: time.Date(2026, 12, day, 9, 0, 0, 0, time.UTC)}}
}

func withRole(update mail.Update, role string) mail.Update {
	update.Role = role
	return update
}

// where says "new", "unclear", "settled" or the id of the application.
func where(log *Log, update mail.Update) string {
	links := log.Apply([]mail.Update{update})
	switch {
	case len(links) == 0:
		return "settled"
	case links[0].Application == nil:
		return "unclear"
	case links[0].Application.ID == "":
		return "new"
	}
	return links[0].Application.ID
}

func TestWhereAnEmailGoes(t *testing.T) {
	developer, tester, data := at("dev", "Software Developer", 1, Applied), at("test", "Tester", 1, Applied), at("data", "Data Engineer Payments", 1, Applied)
	over := at("over", "Cook", 1, Rejected)
	for name, tt := range map[string]struct {
		rows   []*Application
		update mail.Update
		want   string
	}{
		"its text has the title":                   {[]*Application{developer, tester}, from("Example", 5, mail.Rejected, "About the job as Software Developer, no."), "dev"},
		"its text has two titles":                  {[]*Application{developer, tester}, from("Example", 5, mail.Rejected, "Software Developer or Tester, no."), "unclear"},
		"a title that is a part of a longer one":   {[]*Application{tester, at("senior", "Game Tester", 1, Applied)}, from("Example", 5, mail.Rejected, "For Game Tester, no."), "senior"},
		"a rejection that says nothing":            {[]*Application{developer, tester}, from("Example", 5, mail.Rejected, "No."), "unclear"},
		"a rejection when one was made later":      {[]*Application{developer, at("late", "Tester", 9, Applied)}, from("Example", 5, mail.Rejected, "No."), "dev"},
		"a rejection when all are over":            {[]*Application{over, at("2", "Tester", 1, Closed)}, from("Example", 5, mail.Rejected, "No."), "settled"},
		"a confirmation from that day":             {[]*Application{developer, tester}, from("Example", 1, mail.Waiting, "Thanks."), "settled"},
		"a confirmation from another day":          {[]*Application{developer, tester}, from("Example", 9, mail.Waiting, "Thanks."), "unclear"},
		"a confirmation from a new company":        {[]*Application{developer}, from("Bakery", 9, mail.Waiting, "Thanks."), "new"},
		"a rejection from a new company":           {[]*Application{developer}, from("Bakery", 9, mail.Rejected, "No."), "unclear"},
		"a recruiter who names the company":        {[]*Application{developer}, from("Recruiter", 9, mail.Rejected, "Example does not want you as Software Developer."), "dev"},
		"a recruiter for a job of the same day":    {[]*Application{developer}, withRole(from("Recruiter", 1, mail.Waiting, ""), "Software Developer"), "unclear"},
		"a confirmation of a clearly other job":    {[]*Application{data}, withRole(from("Example", 9, mail.Waiting, ""), "Data Engineer Search"), "new"},
		"a confirmation with a typing mistake":     {[]*Application{data}, withRole(from("Example", 9, mail.Waiting, ""), "Data Engineer Paymenst"), "unclear"},
		"a rejection for a job that looks like it": {[]*Application{data}, withRole(from("Example", 9, mail.Rejected, ""), "Data Engineer Search"), "unclear"},
	} {
		t.Run(name, func(t *testing.T) {
			var rows []*Application
			for _, row := range tt.rows {
				own := *row
				rows = append(rows, &own)
			}
			if got := where(&Log{Applications: rows}, tt.update); got != tt.want {
				t.Errorf("got %s, want %s", got, tt.want)
			}
		})
	}
}

func TestAConfirmationOfAnotherJobOnTheSameDayIsNotSettled(t *testing.T) {
	log := &Log{Applications: []*Application{at("data", "Data Engineer", 1, Applied), {Company: "Client", Role: "Tester", Stage: Applied, DateApplied: "2026-12-01"}}}
	if got := where(log, withRole(from("Example", 1, mail.Waiting, ""), "Tester")); got != "unclear" {
		t.Errorf("got %s", got)
	}
}

func TestACompanyFromAPersonsNameIsNotAdded(t *testing.T) {
	update := from("Anna Smith", 9, mail.Waiting, "Thanks.")
	update.IsCompanyGuessed = true
	if got := where(&Log{}, update); got != "unclear" {
		t.Errorf("got %s", got)
	}
}

func TestASecondRejectionDoesNotCloseTheOtherApplication(t *testing.T) {
	log := &Log{Applications: []*Application{at("dev", "Software Developer", 1, Applied), at("test", "Tester", 1, Applied)}}
	links := log.Apply([]mail.Update{withRole(from("Example", 5, mail.Rejected, ""), "Tester"), from("Example", 6, mail.Rejected, "No.")})
	if links[1].Application != nil || log.Applications[0].Stage != Applied {
		t.Errorf("got %+v", links[1].Application)
	}
}

func TestAnUnclearEmailChangesNothing(t *testing.T) {
	log := &Log{Applications: []*Application{at("dev", "Software Developer", 1, Applied), at("test", "Tester", 1, Applied)}}
	before := copyOf(log)
	log.Apply([]mail.Update{from("Example", 5, mail.Rejected, "No.")})
	if after := copyOf(log); len(after) != 2 || after[0] != before[0] || after[1] != before[1] {
		t.Errorf("got %+v", after)
	}
}

func TestAConversationAlsoChangesTheStage(t *testing.T) {
	log := &Log{Applications: []*Application{at("dev", "Software Developer", 1, Applied), at("test", "Tester", 1, Applied)}}
	first, second := withRole(from("Example", 1, mail.Waiting, ""), "Tester"), from("Example", 5, mail.Rejected, "No.")
	first.Email.ID, second.Email.ID = "first", "second"
	log.Read([]mail.Update{first, second}, map[string]string{"first": "talk", "second": "talk"})
	if got := log.Applications[1].Stage; got != Rejected {
		t.Errorf("got %q", got)
	}
}
