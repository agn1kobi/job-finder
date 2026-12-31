package gmailkey

import (
	"bytes"
	"context"
	"errors"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"

	"github.com/agn1kobi/job-finder/internal/testdb"
)

func newStore(t *testing.T, pool *pgxpool.Pool, secret string) *Store {
	t.Helper()
	store, err := NewStore(pool, secret)
	if err != nil {
		t.Fatal(err)
	}
	return store
}

func save(t *testing.T, store *Store, refreshToken string) {
	t.Helper()
	if err := store.Save(context.Background(), &oauth2.Token{RefreshToken: refreshToken}); err != nil {
		t.Fatal(err)
	}
}

func TestLoadGivesTheLastSavedKey(t *testing.T) {
	store := newStore(t, testdb.New(t), "secret")
	save(t, store, "old")
	save(t, store, "new")
	if got, err := store.Load(context.Background()); err != nil || got.RefreshToken != "new" {
		t.Errorf("got %+v and %v", got, err)
	}
}

func TestLoadBeforeConnecting(t *testing.T) {
	if _, err := newStore(t, testdb.New(t), "secret").Load(context.Background()); !errors.Is(err, ErrNotConnected) {
		t.Errorf("got %v", err)
	}
}

func TestTheKeyIsUselessWithoutTheSecret(t *testing.T) {
	pool := testdb.New(t)
	save(t, newStore(t, pool, "secret"), "refresh")
	if _, err := newStore(t, pool, "guess").Load(context.Background()); !errors.Is(err, ErrNotConnected) {
		t.Errorf("got %v", err)
	}
}

func TestTheDatabaseDoesNotShowTheKey(t *testing.T) {
	pool := testdb.New(t)
	save(t, newStore(t, pool, "secret"), "refresh")
	var stored []byte
	if err := pool.QueryRow(context.Background(), "SELECT sealed FROM gmail_key").Scan(&stored); err != nil {
		t.Fatal(err)
	}
	if bytes.Contains(stored, []byte("refresh")) {
		t.Error("the key is readable in the database")
	}
}

func TestConnectedSinceTheKeyWasSaved(t *testing.T) {
	store := newStore(t, testdb.New(t), "secret")
	save(t, store, "refresh")
	if since, err := store.ConnectedSince(context.Background()); err != nil || time.Since(since) > time.Minute {
		t.Errorf("got %v and %v", since, err)
	}
}

func TestNotConnectedWithoutAKey(t *testing.T) {
	if since, err := newStore(t, testdb.New(t), "secret").ConnectedSince(context.Background()); err != nil || !since.IsZero() {
		t.Errorf("got %v and %v", since, err)
	}
}
