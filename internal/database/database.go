// Package database connects to Postgres and keeps its tables up to date.
package database

import (
	"cmp"
	"context"
	"embed"
	"fmt"
	"io/fs"
	"os"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

// localURL is the database from compose.yaml. Only this computer can reach it.
const localURL = "postgres://job-finder:job-finder@127.0.0.1:5432/job-finder" //nolint:gosec // not a secret

// URL is the address of the database: DATABASE_URL, or the local one.
func URL() string {
	return cmp.Or(os.Getenv("DATABASE_URL"), localURL)
}

//go:embed migrations/*.sql
var migrations embed.FS

// Open connects to the database and makes the tables that are missing.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := pgxpool.New(ctx, url)
	if err != nil {
		return nil, err
	}
	if err := pool.Ping(ctx); err != nil {
		pool.Close()
		return nil, fmt.Errorf("no database: start it with docker compose up -d --wait: %w", err)
	}
	if err := pgx.BeginFunc(ctx, pool, func(tx pgx.Tx) error { return migrate(ctx, tx) }); err != nil {
		pool.Close()
		return nil, fmt.Errorf("update the tables: %w", err)
	}
	return pool, nil
}

// migrate runs the files in migrations that this database has not had yet, in
// the order of their names. Never change a file that is on main: add a new one.
func migrate(ctx context.Context, tx pgx.Tx) error {
	// Two programs that start together must not both make the tables. The
	// number has no meaning, it only has to be the same for both.
	if _, err := tx.Exec(ctx, "SELECT pg_advisory_xact_lock(20261231)"); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx, "CREATE TABLE IF NOT EXISTS migrations (name text PRIMARY KEY)"); err != nil {
		return err
	}
	files, err := fs.Glob(migrations, "migrations/*.sql")
	if err != nil {
		return err
	}
	for _, file := range files {
		added, err := tx.Exec(ctx, "INSERT INTO migrations (name) VALUES ($1) ON CONFLICT DO NOTHING", file)
		if err != nil {
			return err
		}
		if added.RowsAffected() == 0 {
			continue // done before
		}
		content, err := migrations.ReadFile(file)
		if err != nil {
			return err
		}
		if _, err := tx.Exec(ctx, string(content)); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return nil
}
