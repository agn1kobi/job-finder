// Package backup copies the whole database to a file, and proves that the file
// can be restored.
package backup

import (
	"bytes"
	"context"
	"crypto/rand"
	"errors"
	"fmt"
	"io"
	"maps"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// Make writes a backup into the folder, tests it, and removes old ones that
// are no longer needed. It returns how many rows are in the backup. A backup
// that fails the test is not kept, and then the old ones stay.
func Make(ctx context.Context, pool *pgxpool.Pool, folder string, now time.Time) (rows int, err error) {
	if err := os.MkdirAll(folder, 0o700); err != nil {
		return 0, err
	}
	path := filepath.Join(folder, now.Format(nameLayout))
	partial := path + ".partial"
	defer os.Remove(partial) // does nothing after the rename below
	counts, err := dump(ctx, pool, partial)
	if err != nil {
		return 0, fmt.Errorf("make the backup: %w", err)
	}
	if err := check(ctx, pool, partial, counts); err != nil {
		return 0, fmt.Errorf("test the backup: %w", err)
	}
	if err := os.Rename(partial, path); err != nil {
		return 0, err
	}
	for _, count := range counts {
		rows += count
	}
	return rows, removeOld(folder)
}

// dump writes the database to a file, and returns the rows of each table at
// that same moment. Other programs can go on saving in the meantime.
func dump(ctx context.Context, pool *pgxpool.Pool, path string) (counts map[string]int, err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600) // only you can read it
	if err != nil {
		return nil, err
	}
	defer file.Close()
	options := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err = pgx.BeginTxFunc(ctx, pool, options, func(tx pgx.Tx) error {
		// The snapshot lets pg_dump see exactly what we count here.
		var snapshot string
		if err := tx.QueryRow(ctx, "SELECT pg_export_snapshot()").Scan(&snapshot); err != nil {
			return err
		}
		if counts, err = countRows(ctx, tx); err != nil {
			return err
		}
		return postgres(ctx, nil, file, "pg_dump", "--format=custom", "--snapshot="+snapshot, "--dbname="+pool.Config().ConnString())
	})
	if err != nil {
		return nil, err
	}
	return counts, errors.Join(file.Sync(), file.Close())
}

// check restores a backup into a new, temporary database, and compares the
// number of rows in every table.
func check(ctx context.Context, pool *pgxpool.Pool, path string, want map[string]int) error {
	name := "backup_test_" + strings.ToLower(rand.Text())
	if _, err := pool.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		return err
	}
	err := restoreAndCompare(ctx, pool, name, path, want)
	_, dropErr := pool.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)")
	return errors.Join(err, dropErr)
}

func restoreAndCompare(ctx context.Context, pool *pgxpool.Pool, name, path string, want map[string]int) error {
	address, err := url.Parse(pool.Config().ConnString())
	if err != nil {
		return err
	}
	address.Path = "/" + name
	if err := load(ctx, address.String(), path); err != nil {
		return err
	}
	copied, err := pgx.Connect(ctx, address.String())
	if err != nil {
		return err
	}
	defer copied.Close(ctx)
	got, err := countRows(ctx, copied)
	if err != nil {
		return err
	}
	if !maps.Equal(got, want) {
		return fmt.Errorf("the restored tables have %v rows, but the database has %v", got, want)
	}
	return nil
}

// querier is a connection or a transaction.
type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

// countRows returns the number of rows of every table.
func countRows(ctx context.Context, db querier) (map[string]int, error) {
	rows, err := db.Query(ctx, "SELECT tablename::text FROM pg_tables WHERE schemaname = 'public'")
	if err != nil {
		return nil, err
	}
	tables, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	counts := map[string]int{}
	for _, table := range tables {
		var count int
		if err := db.QueryRow(ctx, "SELECT count(*) FROM "+pgx.Identifier{table}.Sanitize()).Scan(&count); err != nil {
			return nil, err
		}
		counts[table] = count
	}
	return counts, nil
}

// Restore puts a backup back. It refuses when the database has applications,
// because it replaces everything that is there.
func Restore(ctx context.Context, address, path string) error {
	if _, err := os.Stat(path); err != nil {
		return err // before we empty anything
	}
	db, err := pgx.Connect(ctx, address)
	if err != nil {
		return err
	}
	defer db.Close(ctx)
	counts, err := countRows(ctx, db)
	if err != nil {
		return err
	}
	if counts["applications"] > 0 {
		return fmt.Errorf("the database still has %d applications, so nothing was changed: restore only into an empty one", counts["applications"])
	}
	// A new database can have empty tables already, and those are in the way.
	if _, err := db.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		return err
	}
	return load(ctx, address, path)
}

// load reads a backup into a database without tables: all of it, or nothing.
func load(ctx context.Context, address, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return postgres(ctx, file, nil, "pg_restore", "--single-transaction", "--exit-on-error", "--dbname="+address)
}

// postgres runs a Postgres program inside the container. There it always has
// the version of the database, and you do not need to install it. The address
// of the local database is the same inside the container.
func postgres(ctx context.Context, in io.Reader, out io.Writer, program string, args ...string) error {
	command := exec.CommandContext(ctx, "docker", append([]string{"compose", "exec", "-T", "database", program}, args...)...) //nolint:gosec // our own arguments
	var problem bytes.Buffer
	command.Stdin, command.Stdout, command.Stderr = in, out, &problem
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s: %w: %s", program, err, strings.TrimSpace(problem.String()))
	}
	return nil
}
