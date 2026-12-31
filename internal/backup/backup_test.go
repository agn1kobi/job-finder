package backup

import (
	"context"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/testdb"
)

func withData(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := testdb.New(t)
	_, err := pool.Exec(context.Background(), `
		INSERT INTO companies (name, kvk) VALUES ('Example', '');
		INSERT INTO applications (company, company_id, role, stage, note)
			SELECT name, id, 'Developer', 'applied', 'é and "quotes"' FROM companies UNION ALL SELECT name, id, 'Tester', 'to apply', '' FROM companies;
		INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw)
			VALUES ('a', 'a', now(), '', '', 'Your application', '', '{"zero": "\u0000"}')`)
	if err != nil {
		t.Fatal(err)
	}
	return pool
}

func content(t *testing.T, pool *pgxpool.Pool) string {
	t.Helper()
	var all string
	err := pool.QueryRow(context.Background(), `SELECT (SELECT string_agg(a::text, ';' ORDER BY id) FROM applications a)
		|| (SELECT string_agg(e::text, ';' ORDER BY id) FROM emails e)`).Scan(&all)
	if err != nil {
		t.Fatal(err)
	}
	return all
}

func save(t *testing.T, pool *pgxpool.Pool) (path string) {
	t.Helper()
	file, _, err := Temporary(context.Background(), pool)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	all, err := io.ReadAll(file)
	if err != nil {
		t.Fatal(err)
	}
	path = filepath.Join(t.TempDir(), "backup.dump")
	if err := os.WriteFile(path, all, 0o600); err != nil {
		t.Fatal(err)
	}
	return path
}

func TestTemporaryCountsTheRows(t *testing.T) {
	file, rows, err := Temporary(context.Background(), withData(t))
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	if rows < 3 {
		t.Errorf("got %d rows", rows)
	}
}

func TestABackupRestoresEverything(t *testing.T) {
	ctx := context.Background()
	pool := withData(t)
	path := save(t, pool)
	empty := testdb.New(t)
	if err := Restore(ctx, empty.Config().ConnString(), path); err != nil {
		t.Fatal(err)
	}
	empty.Reset()
	if got, want := content(t, empty), content(t, pool); got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
	if _, err := empty.Exec(ctx, "INSERT INTO applications (company, company_id, role, stage, note) SELECT name, id, '', 'skipped', '' FROM companies"); err != nil {
		t.Error(err)
	}
}

func TestRestoreNeverReplacesApplications(t *testing.T) {
	ctx := context.Background()
	pool := withData(t)
	path := save(t, pool)
	before := content(t, pool)
	err := Restore(ctx, pool.Config().ConnString(), path)
	if err == nil || !strings.Contains(err.Error(), "2 applications") || content(t, pool) != before {
		t.Errorf("got %v, and the data must stay", err)
	}
}
