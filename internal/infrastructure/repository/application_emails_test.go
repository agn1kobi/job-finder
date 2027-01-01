package repository

import (
	"context"
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func storeEmail(t *testing.T, store *Applications, id, thread string, day int, read mail.Update) mail.Update {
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

func emailIDs(t *testing.T, store *Applications, application string) []string {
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

func TestReadEmailsLinksThem(t *testing.T) {
	ctx := context.Background()
	store := storeWith(t,
		&application.Application{Company: "Example", Role: "Backend Developer", Stage: application.Applied},
		&application.Application{Company: "Example", Role: "Data Engineer", Stage: application.Applied})
	updates := []mail.Update{
		storeEmail(t, store, "backend", "talk", 1, mail.Update{Role: "Backend Developer", Result: mail.Interview}),
		storeEmail(t, store, "data", "both", 1, mail.Update{Role: "Data Engineer", Result: mail.Waiting}),
		storeEmail(t, store, "backend again", "both", 2, mail.Update{Role: "Backend Developer", Result: mail.Rejected}),
		storeEmail(t, store, "no role", "", 3, mail.Update{Result: mail.Rejected}),
		storeEmail(t, store, "no role in a known talk", "talk", 4, mail.Update{Result: mail.Rejected}),
	}
	storeEmail(t, store, "says nothing", "talk", 5, mail.Update{})
	storeEmail(t, store, "which one", "both", 5, mail.Update{})
	storeEmail(t, store, "newsletter", "", 5, mail.Update{})

	apps := loadAll(t, store)
	backend, data := apps[0].ID, apps[1].ID
	for range 2 {
		if err := store.ReadEmails(ctx, updates); err != nil {
			t.Fatal(err)
		}
		if got, want := emailIDs(t, store, backend), []string{"says nothing", "no role in a known talk", "backend again", "backend"}; !slices.Equal(got, want) {
			t.Errorf("Backend Developer: got %q, want %q", got, want)
		}
		if got, want := emailIDs(t, store, data), []string{"data"}; !slices.Equal(got, want) {
			t.Errorf("Data Engineer: got %q, want %q", got, want)
		}
	}
	counts, err := store.CountEmails(ctx)
	if err != nil || len(counts) != 2 || counts[backend] != 4 || counts[data] != 1 {
		t.Errorf("got %v and %v", counts, err)
	}
}
