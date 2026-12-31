// Package gmailkey keeps the key to your Gmail in the database, encrypted, so
// that somebody with only the database or a backup cannot read your email.
package gmailkey

import (
	"context"
	"crypto/aes"
	"crypto/cipher"
	"crypto/hkdf"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/oauth2"
)

type Store struct {
	pool   *pgxpool.Pool
	cipher cipher.AEAD
}

var ErrNotConnected = errors.New("this app cannot read your Gmail yet: click \"Connect Gmail\"")

func NewStore(pool *pgxpool.Pool, secret string) (*Store, error) {
	key, err := hkdf.Key(sha256.New, []byte(secret), nil, "gmail key", 32)
	if err != nil {
		return nil, err
	}
	block, err := aes.NewCipher(key)
	if err != nil {
		return nil, err
	}
	sealer, err := cipher.NewGCMWithRandomNonce(block)
	return &Store{pool: pool, cipher: sealer}, err
}

func (s *Store) Save(ctx context.Context, token *oauth2.Token) error {
	content, err := json.Marshal(token) //nolint:gosec // it is encrypted before it is stored
	if err != nil {
		return err
	}
	sealed := s.cipher.Seal(nil, nil, content, nil) //nolint:gosec // this cipher makes its own random nonce
	_, err = s.pool.Exec(ctx, `INSERT INTO gmail_key (sealed) VALUES ($1)
		ON CONFLICT (only_one) DO UPDATE SET sealed = excluded.sealed, saved_at = now()`, sealed)
	return err
}

// ConnectedSince is zero when there is no key.
func (s *Store) ConnectedSince(ctx context.Context) (since time.Time, err error) {
	if _, err := s.Load(ctx); errors.Is(err, ErrNotConnected) {
		return since, nil
	} else if err != nil {
		return since, err
	}
	return since, s.pool.QueryRow(ctx, "SELECT saved_at FROM gmail_key").Scan(&since)
}

func (s *Store) Load(ctx context.Context) (*oauth2.Token, error) {
	var sealed []byte
	err := s.pool.QueryRow(ctx, "SELECT sealed FROM gmail_key").Scan(&sealed)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, ErrNotConnected
	}
	if err != nil {
		return nil, err
	}
	content, err := s.cipher.Open(nil, nil, sealed, nil)
	if err != nil {
		return nil, ErrNotConnected // sealed with an earlier secret
	}
	token := new(oauth2.Token)
	return token, json.Unmarshal(content, token)
}
