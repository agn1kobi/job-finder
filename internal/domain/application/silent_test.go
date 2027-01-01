package application

import (
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func december(day int) time.Time { return time.Date(2026, 12, day, 9, 0, 0, 0, time.UTC) }

func rejectedWhenSilent(row Application) Application {
	(&Log{Applications: []*Application{&row}}).RejectSilent(december(31))
	return row
}

func TestRejectSilent(t *testing.T) {
	for name, tt := range map[string]struct {
		row  Application
		want Stage
	}{
		"30 days":                            {Application{Stage: Applied, DateApplied: "2026-12-01"}, Rejected},
		"29 days":                            {Application{Stage: Applied, DateApplied: "2026-12-02"}, Applied},
		"30 days since a later email":        {Application{Stage: Applied, DateApplied: "2026-11-01", StageAt: "2026-12-01T09:00:00Z"}, Rejected},
		"29 days since you brought it back":  {Application{Stage: Applied, DateApplied: "2026-11-01", StageAt: "2026-12-02T09:00:00Z"}, Applied},
		"no date":                            {Application{Stage: Applied}, Applied},
		"in progress, 30 days":               {Application{Stage: InProgress, DateApplied: "2026-11-01", StageAt: "2026-12-01T09:00:00Z"}, Rejected},
		"in progress, 29 days":               {Application{Stage: InProgress, DateApplied: "2026-11-01", StageAt: "2026-12-02T09:00:00Z"}, InProgress},
		"to apply":                           {Application{Stage: ToApply, FirstShown: "2026-11-01"}, ToApply},
		"a duplicate, which has no say here": {Application{Stage: Applied, DateApplied: "2026-11-01", OriginalID: "1"}, Applied},
	} {
		t.Run(name, func(t *testing.T) {
			if got := rejectedWhenSilent(tt.row).Stage; got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func silentThenEmail(result mail.Result, sent time.Time) Application {
	row := rejectedWhenSilent(Application{Company: "Example", Role: "Tester", Stage: Applied, DateApplied: "2026-12-01"})
	log := &Log{Applications: []*Application{&row}}
	log.Apply([]mail.Update{{Company: "Example", Role: "Tester", Result: result, Email: mail.Email{Date: sent}}})
	return row
}

func TestAnEmailAfterTheSilence(t *testing.T) {
	late := december(31).AddDate(0, 0, 5)
	for name, tt := range map[string]struct {
		result mail.Result
		sent   time.Time
		want   Stage
	}{
		"an invitation":       {mail.Interview, late, InProgress},
		"still looking at it": {mail.Waiting, late, Applied},
		"a rejection":         {mail.Rejected, late, Rejected},
		"an invitation from before, placed by hand": {mail.Interview, december(10), InProgress},
		"the confirmation from when you applied":    {mail.Waiting, december(1), Rejected},
	} {
		t.Run(name, func(t *testing.T) {
			if got := silentThenEmail(tt.result, tt.sent).Stage; got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestTheWaitStartsAgainWhenAnEmailBringsItBack(t *testing.T) {
	row := silentThenEmail(mail.Waiting, december(31))
	if got := DaysWaiting(&row, december(31)); got != 0 {
		t.Errorf("got %d days", got)
	}
}

func TestAnotherConfirmationStartsTheWaitAgain(t *testing.T) {
	row := Application{Company: "Example", Role: "Tester", Stage: Applied, DateApplied: "2026-12-01"}
	log := &Log{Applications: []*Application{&row}}
	log.Apply([]mail.Update{{Company: "Example", Role: "Tester", Result: mail.Waiting, Email: mail.Email{Date: december(20)}}})
	if got := DaysWaiting(&row, december(31)); got != 11 {
		t.Errorf("got %d days, want 11", got)
	}
}

func invitedOnce() Application {
	return Application{Company: "Example", Role: "Tester", Stage: InProgress, DateApplied: "2026-11-01", StageAt: exactly(december(1))}
}

func afterAnEmail(row Application, result mail.Result, sent time.Time) Application {
	log := &Log{Applications: []*Application{&row}}
	log.Apply([]mail.Update{{Company: "Example", Role: "Tester", Result: result, Email: mail.Email{Date: sent}}})
	return row
}

func TestTheSameInvitationDoesNotBringItBack(t *testing.T) {
	if got := afterAnEmail(rejectedWhenSilent(invitedOnce()), mail.Interview, december(1)).Stage; got != Rejected {
		t.Errorf("got %q", got)
	}
}

func TestANewInvitationBringsItBack(t *testing.T) {
	if got := afterAnEmail(rejectedWhenSilent(invitedOnce()), mail.Interview, december(31)).Stage; got != InProgress {
		t.Errorf("got %q", got)
	}
}

func TestEveryEmailDuringInterviewsStartsTheWaitAgain(t *testing.T) {
	for _, result := range []mail.Result{mail.Interview, mail.Waiting} {
		t.Run(string(result), func(t *testing.T) {
			row := afterAnEmail(invitedOnce(), result, december(20))
			if got := DaysWaiting(&row, december(31)); got != 11 || row.Stage != InProgress {
				t.Errorf("got %d days in %q, want 11 in progress", got, row.Stage)
			}
		})
	}
}
