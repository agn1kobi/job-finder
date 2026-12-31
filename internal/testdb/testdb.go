// Package testdb gives each test its own empty database.
package testdb

import (
	"context"
	"crypto/rand"
	"net/url"
	"os"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/database"
)

// New makes a database with our tables, and drops it after the test. It never
// touches your real one. Without Postgres the test is skipped, except on
// GitHub, where that must not go unnoticed.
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
	name := "test_" + strings.ToLower(rand.Text())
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
	t.Cleanup(pool.Close) // runs before the drop: the last cleanup goes first
	return pool
}
