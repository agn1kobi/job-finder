package database

import (
	"cmp"
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"os"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

const localURL = "postgres://job-finder:job-finder@127.0.0.1:5432/job-finder" //nolint:gosec // not a secret

func URL() string {
	return cmp.Or(os.Getenv("DATABASE_URL"), localURL)
}

//go:embed migrations/*.sql
var migrations embed.FS

// Connect makes no connection yet. The first query does, so that a visitor who
// is not signed in cannot wake a sleeping database.
func Connect(ctx context.Context, url string) (*pgxpool.Pool, error) {
	config, err := pgxpool.ParseConfig(url)
	if err != nil {
		return nil, err
	}
	if !isLocal(config.ConnConfig.Host) && !isSecure(config.ConnConfig) {
		return nil, errors.New("the database is on another computer, so its address needs sslmode=verify-full")
	}
	config.MaxConnIdleTime = time.Minute
	return pgxpool.NewWithConfig(ctx, config)
}

func isLocal(host string) bool {
	return host == "localhost" || net.ParseIP(host).IsLoopback()
}

func isSecure(config *pgx.ConnConfig) bool {
	return config.TLSConfig != nil && !config.TLSConfig.InsecureSkipVerify && len(config.Fallbacks) == 0
}

// Open also brings the tables up to date.
func Open(ctx context.Context, url string) (*pgxpool.Pool, error) {
	pool, err := Connect(ctx, url)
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

// Never change a migration that is on main: databases that had it skip it. Add a new one.
func migrate(ctx context.Context, tx pgx.Tx) error {
	// Two programs that start together must not both make the tables. The number has
	// no meaning, it only has to be the same for both.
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
		if err := migrateOnce(ctx, tx, file); err != nil {
			return fmt.Errorf("%s: %w", file, err)
		}
	}
	return nil
}

func migrateOnce(ctx context.Context, tx pgx.Tx, file string) error {
	added, err := tx.Exec(ctx, "INSERT INTO migrations (name) VALUES ($1) ON CONFLICT DO NOTHING", file)
	if err != nil || added.RowsAffected() == 0 {
		return err
	}
	content, err := migrations.ReadFile(file)
	if err != nil {
		return err
	}
	_, err = tx.Exec(ctx, string(content))
	return err
}
