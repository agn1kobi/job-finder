package repository

import (
	"context"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

func storeWithRejection(t *testing.T) (*Applications, []mail.Update) {
	t.Helper()
	store := storeWith(t, &application.Application{Company: "Example", Role: "Tester", Stage: application.Applied})
	return store, []mail.Update{storeEmail(t, store, "no", "", 9, mail.Update{Role: "Tester", Result: mail.Rejected})}
}

func stageAfterReading(t *testing.T, store *Applications, updates []mail.Update) application.Stage {
	t.Helper()
	if err := store.ReadEmails(context.Background(), updates); err != nil {
		t.Fatal(err)
	}
	return loadAll(t, store)[0].Stage
}

func TestASureEmailChangesItsApplication(t *testing.T) {
	store, updates := storeWithRejection(t)
	if got := stageAfterReading(t, store, updates); got != application.Rejected {
		t.Errorf("got %q", got)
	}
}

func TestAnIgnoredEmailChangesNothing(t *testing.T) {
	store, updates := storeWithRejection(t)
	if err := store.Ignore(context.Background(), "no"); err != nil {
		t.Fatal(err)
	}
	if got := stageAfterReading(t, store, updates); got != application.Applied {
		t.Errorf("got %q", got)
	}
}

func TestAnEmailStaysWhereItWasPut(t *testing.T) {
	store, updates := storeWithRejection(t)
	stageAfterReading(t, store, updates)
	updates[0].Role = ""
	err := store.Update(context.Background(), func(log *application.Log) error {
		log.Applications = append(log.Applications, &application.Application{Company: "Example", Role: "Cook", Stage: application.Applied})
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	stageAfterReading(t, store, updates)
	if got := emailIDs(t, store, loadAll(t, store)[0].ID); len(got) != 1 {
		t.Errorf("got %v", got)
	}
}

func TestReadingSavesNothingWhenALinkFails(t *testing.T) {
	store, updates := storeWithRejection(t)
	_, err := store.pool.Exec(context.Background(), `
		CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE 'the database stopped'; END $$;
		CREATE TRIGGER refuse BEFORE INSERT ON email_links EXECUTE FUNCTION refuse()`)
	if err != nil {
		t.Fatal(err)
	}
	if err := store.ReadEmails(context.Background(), updates); err == nil {
		t.Fatal("the link could not be saved, so it must say so")
	}
	if got := loadAll(t, store)[0].Stage; got != application.Applied {
		t.Errorf("got %q, want no change", got)
	}
}
