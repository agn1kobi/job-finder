package command

import (
	"context"
	"errors"
	"net/http"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/infrastructure/gmail"
)

// The only email is a confirmation.
var confirmed = time.UnixMilli(1796725434000)

func stageAfterChecks(t *testing.T, c testCommands, days ...int) application.Stage {
	t.Helper()
	for _, day := range days {
		c.Now = func() time.Time { return confirmed.AddDate(0, 0, day) }
		if _, err := c.CheckEmail(ctx, ignore); err != nil {
			t.Fatal(err)
		}
	}
	return onlyStage(t, c)
}

func onlyStage(t *testing.T, c testCommands) application.Stage {
	t.Helper()
	log, err := c.Applications.Load(ctx)
	if err != nil || len(log.Applications) != 1 {
		t.Fatalf("got %+v and %v", log, err)
	}
	return log.Applications[0].Stage
}

func TestCheckEmailRejectsAfterALongSilence(t *testing.T) {
	for name, tt := range map[string]struct {
		days []int
		want application.Stage
	}{
		"too early":                            {[]int{29}, application.Applied},
		"after 30 days":                        {[]int{0, 30}, application.Rejected},
		"the same emails do not bring it back": {[]int{30, 31, 32}, application.Rejected},
	} {
		t.Run(name, func(t *testing.T) {
			if got := stageAfterChecks(t, newCommands(t), tt.days...); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestNothingIsRejectedWhenTheEmailCannotBeRead(t *testing.T) {
	c := newCommands(t)
	stageAfterChecks(t, c, 0)
	c.Now = func() time.Time { return confirmed.AddDate(0, 0, 40) }
	c.Inbox = &gmail.Account{Connect: func(context.Context) (*http.Client, error) { return nil, errors.New("sign in again") }}
	if _, err := c.CheckEmail(ctx, ignore); err == nil {
		t.Fatal("want an error")
	}
	if got := onlyStage(t, c); got != application.Applied {
		t.Errorf("got %q", got)
	}
}
