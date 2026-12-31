package backup

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/testdb"
)

var noon = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

// withData is a database with two applications and an email.
func withData(t *testing.T) *pgxpool.Pool {
	t.Helper()
	pool := testdb.New(t)
	_, err := pool.Exec(context.Background(), `
		INSERT INTO applications (company, role, kvk, status, note, result) VALUES
			('Example', 'Developer', '08013836', 'applied', 'é and "quotes"', 'waiting'), ('Voorbeeld', 'Tester', '', 'to apply', '', '');
		INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw)
			VALUES ('a', 'a', now(), '', '', 'Your application', '', '{"zero": "\u0000"}')`)
	if err != nil {
		t.Fatal(err)
	}
	return pool
}

// content is everything in the tables that matter here, as text.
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

func TestABackupRestoresEverything(t *testing.T) {
	ctx := context.Background()
	pool, folder := withData(t), filepath.Join(t.TempDir(), "backups")
	rows, err := Make(ctx, pool, folder, noon)
	if err != nil || rows < 3 {
		t.Fatalf("got %d rows and %v", rows, err)
	}
	path := filepath.Join(folder, "2026-12-30T12-00-00.dump")
	if info, err := os.Stat(path); err != nil || info.Mode().Perm() != 0o600 {
		t.Fatalf("got %v and %v, want a file that only you can read", info, err)
	}

	empty := testdb.New(t)
	if err := Restore(ctx, empty.Config().ConnString(), path); err != nil {
		t.Fatal(err)
	}
	empty.Reset() // its connections still know the old tables
	if got, want := content(t, empty), content(t, pool); got != want {
		t.Errorf("\n got %s\nwant %s", got, want)
	}
	// The numbers must go on after the restored ones.
	if _, err := empty.Exec(ctx, "INSERT INTO applications (company, role, kvk, status, note, result) VALUES ('New', '', '', 'skip', '', '')"); err != nil {
		t.Error(err)
	}
}

func TestRestoreNeverReplacesApplications(t *testing.T) {
	ctx := context.Background()
	pool, folder := withData(t), t.TempDir()
	if _, err := Make(ctx, pool, folder, noon); err != nil {
		t.Fatal(err)
	}
	before := content(t, pool)
	err := Restore(ctx, pool.Config().ConnString(), filepath.Join(folder, noon.Format(nameLayout)))
	if err == nil || !strings.Contains(err.Error(), "2 applications") || content(t, pool) != before {
		t.Errorf("got %v, and the data must stay", err)
	}
}

func TestCheckNoticesABadBackup(t *testing.T) {
	ctx := context.Background()
	pool, path := withData(t), filepath.Join(t.TempDir(), "bad.dump")
	counts, err := dump(ctx, pool, path)
	if err != nil {
		t.Fatal(err)
	}
	if err := check(ctx, pool, path, counts); err != nil {
		t.Errorf("a good backup: %v", err)
	}
	counts["emails"]++
	if err := check(ctx, pool, path, counts); err == nil {
		t.Error("an email is missing in the backup, and nobody noticed")
	}
	counts["emails"]--
	if err := os.Truncate(path, 2000); err != nil { // the disk was full
		t.Fatal(err)
	}
	if err := check(ctx, pool, path, counts); err == nil {
		t.Error("half of the file is missing, and nobody noticed")
	}
}
