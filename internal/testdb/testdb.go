package testdb

import (
	"context"
	"crypto/rand"
	"fmt"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/infrastructure/database"
)

// Without Postgres the test is skipped, except on GitHub, where that must not go unnoticed.
func New(t *testing.T) *pgxpool.Pool {
	t.Helper()
	ctx := context.Background()
	server, err := pgx.Connect(ctx, database.URL())
	if err != nil {
		if os.Getenv("CI") != "" {
			t.Fatal(err)
		}
		t.Skip("no database: start it with docker compose up -d --wait")
	}
	removeOld(t, server)
	name := fmt.Sprintf("test_%d_%s", time.Now().Unix(), strings.ToLower(rand.Text()))
	if _, err := server.Exec(ctx, "CREATE DATABASE "+name); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := server.Exec(ctx, "DROP DATABASE "+name+" WITH (FORCE)"); err != nil {
			t.Error(err)
		}
		if err := server.Close(ctx); err != nil {
			t.Error(err)
		}
	})
	address, err := url.Parse(database.URL())
	if err != nil {
		t.Fatal(err)
	}
	address.Path = "/" + name
	pool, err := database.Open(ctx, address.String())
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return pool
}

// A test that is stopped halfway leaves its database behind.
func removeOld(t *testing.T, server *pgx.Conn) {
	t.Helper()
	rows, err := server.Query(context.Background(), `
		SELECT datname FROM pg_database
		WHERE datname ~ '^test_[0-9]+_' AND split_part(datname, '_', 2)::bigint < extract(epoch FROM now()) - 3600`)
	if err != nil {
		t.Fatal(err)
	}
	names, err := pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		t.Fatal(err)
	}
	for _, name := range names {
		if _, err := server.Exec(context.Background(), "DROP DATABASE IF EXISTS "+name+" WITH (FORCE)"); err != nil {
			t.Log(err) // another test can be removing it too
		}
	}
}
