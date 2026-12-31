package repository

import (
	"context"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func storeWithRejection(t *testing.T) (*Applications, *pgxpool.Pool) {
	t.Helper()
	pool := testdb.New(t)
	_, err := pool.Exec(context.Background(), `
		INSERT INTO companies (name, kvk) VALUES ('Example', '');
		INSERT INTO applications (company, company_id, role, stage, note) SELECT name, id, 'Tester', 'applied', '' FROM companies;
		INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw) VALUES ('no', '', '2026-12-09', '', '', '', '', '{}');
		INSERT INTO email_links (email_id, company, role, result) VALUES ('no', 'Example', 'Tester', 'rejected')`)
	if err != nil {
		t.Fatal(err)
	}
	return NewApplications(pool), pool
}

func TestAcceptSavesNothingWhenTheLinkFails(t *testing.T) {
	store, pool := storeWithRejection(t)
	_, err := pool.Exec(context.Background(), `
		CREATE FUNCTION refuse() RETURNS trigger LANGUAGE plpgsql AS $$ BEGIN RAISE 'the database stopped'; END $$;
		CREATE TRIGGER refuse BEFORE UPDATE ON email_links EXECUTE FUNCTION refuse()`)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := store.Accept(context.Background(), []string{"no"}); err == nil {
		t.Fatal("the link could not be saved, so it must say so")
	}
	log, err := store.Load(context.Background())
	if err != nil || log.Applications[0].Stage != application.Applied {
		t.Errorf("got %+v and %v, want no change", log.Applications[0], err)
	}
}
