package repository

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func TestAboutApplications(t *testing.T) {
	ctx := context.Background()
	store := NewEmails(testdb.New(t))
	day := func(d int) time.Time { return time.Date(2026, 12, d, 12, 0, 0, 0, time.UTC) }
	var messages []mail.Message
	for i, email := range []mail.Email{
		{Subject: "Je sollicitatie", Date: day(9)},
		{Subject: "Hello", Body: "Thank you for applying.", FromName: "Example", FromAddress: "jobs@example.com", Date: day(5)},
		{Subject: "Lunch?", Date: day(6)},
		{Subject: "Jobs you applied for", FromAddress: "jobalerts-noreply@linkedin.com", Date: day(7)},
	} {
		email.ID = fmt.Sprint(i)
		messages = append(messages, mail.Message{Email: email, Raw: []byte("{}")})
	}
	if err := store.Save(ctx, messages); err != nil {
		t.Fatal(err)
	}
	got, err := store.AboutApplications(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Body != "Thank you for applying." || got[0].FromName != "Example" || got[1].Subject != "Je sollicitatie" {
		t.Errorf("got %+v, want the email of day 5 and then day 9", got)
	}
}
