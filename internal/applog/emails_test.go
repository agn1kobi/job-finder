package applog

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/mail"
)

// storeEmail saves an email of a day in December, and adds it to what we read in it.
func storeEmail(t *testing.T, store *Store, id, thread string, day int, read mail.Update) mail.Update {
	t.Helper()
	sent := time.Date(2026, 12, day, 9, 0, 0, 0, time.UTC)
	_, err := store.pool.Exec(context.Background(), `
		INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw)
		VALUES ($1, $2, $3, '', 'jobs@example.com', $1, '', '{}')`, id, thread, sent)
	if err != nil {
		t.Fatal(err)
	}
	read.Company, read.Email = "Example", mail.Email{ID: id, Date: sent}
	return read
}

func emailIDs(t *testing.T, store *Store, application int64) []string {
	t.Helper()
	emails, err := store.Emails(context.Background(), application)
	if err != nil {
		t.Fatal(err)
	}
	var ids []string
	for _, email := range emails {
		ids = append(ids, email.ID)
	}
	return ids
}

func TestLinkEmails(t *testing.T) {
	ctx := context.Background()
	store := storeWith(t,
		&Application{Company: "Example", Role: "Backend Developer", Status: "applied"},
		&Application{Company: "Example", Role: "Data Engineer", Status: "applied"})
	updates := []mail.Update{
		storeEmail(t, store, "backend", "talk", 1, mail.Update{Role: "Backend Developer", Result: mail.Interview}),
		storeEmail(t, store, "data", "both", 1, mail.Update{Role: "Data Engineer", Result: mail.Waiting}),
		storeEmail(t, store, "backend again", "both", 2, mail.Update{Role: "Backend Developer", Result: mail.Rejected}),
		storeEmail(t, store, "no role", "", 3, mail.Update{Result: mail.Rejected}),
		storeEmail(t, store, "no role in a known talk", "talk", 4, mail.Update{Result: mail.Rejected}),
	}
	storeEmail(t, store, "says nothing", "talk", 5, mail.Update{}) // not in updates, like the real ones
	storeEmail(t, store, "which one", "both", 5, mail.Update{})
	storeEmail(t, store, "newsletter", "", 5, mail.Update{})

	for range 2 { // doing it again gives the same links
		if err := store.LinkEmails(ctx, updates); err != nil {
			t.Fatal(err)
		}
		if got, want := emailIDs(t, store, 1), []string{"says nothing", "no role in a known talk", "backend again", "backend"}; !slices.Equal(got, want) {
			t.Errorf("Backend Developer: got %q, want %q", got, want)
		}
		if got, want := emailIDs(t, store, 2), []string{"data"}; !slices.Equal(got, want) {
			t.Errorf("Data Engineer: got %q, want %q", got, want)
		}
	}
	counts, err := store.CountEmails(ctx)
	if err != nil || len(counts) != 2 || counts[1] != 4 || counts[2] != 1 {
		t.Errorf("got %v and %v", counts, err)
	}
}
