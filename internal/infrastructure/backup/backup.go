package backup

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Maker struct{ Pool *pgxpool.Pool }

// Make is for a backup for somebody who downloads it. The user of the app may
// not make a second database, so this cannot try to restore it.
func (m Maker) Make(ctx context.Context) (content io.ReadCloser, rows int, err error) {
	folder, err := os.MkdirTemp("", "backup")
	if err != nil {
		return nil, 0, err
	}
	defer os.RemoveAll(folder)
	path := filepath.Join(folder, "backup.dump")
	counts, err := dump(ctx, m.Pool, path)
	if err != nil {
		return nil, 0, fmt.Errorf("make the backup: %w", err)
	}
	file, err := os.Open(path)
	if err != nil {
		return nil, 0, err
	}
	if err := postgres(ctx, file, io.Discard, "pg_restore", "--list"); err != nil {
		return nil, 0, errors.Join(fmt.Errorf("read the backup: %w", err), file.Close())
	}
	if _, err := file.Seek(0, io.SeekStart); err != nil {
		return nil, 0, errors.Join(err, file.Close())
	}
	return file, total(counts), nil
}

func total(counts map[string]int) (rows int) {
	for _, count := range counts {
		rows += count
	}
	return rows
}

func dump(ctx context.Context, pool *pgxpool.Pool, path string) (counts map[string]int, err error) {
	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_TRUNC, 0o600)
	if err != nil {
		return nil, err
	}
	defer file.Close()
	options := pgx.TxOptions{IsoLevel: pgx.RepeatableRead, AccessMode: pgx.ReadOnly}
	err = pgx.BeginTxFunc(ctx, pool, options, func(tx pgx.Tx) error {
		// The snapshot lets pg_dump see exactly the rows that we count here.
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

type querier interface {
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
}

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

func Restore(ctx context.Context, address, path string) error {
	if _, err := os.Stat(path); err != nil {
		return err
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
	if _, err := db.Exec(ctx, "DROP SCHEMA public CASCADE; CREATE SCHEMA public"); err != nil {
		return err
	}
	return load(ctx, address, path)
}

func load(ctx context.Context, address, path string) error {
	file, err := os.Open(path)
	if err != nil {
		return err
	}
	defer file.Close()
	return postgres(ctx, file, nil, "pg_restore", "--single-transaction", "--exit-on-error", "--dbname="+address)
}

// On your computer the programs run in the container of the database, because their
// version must fit. In the container of the app they are already there.
func postgres(ctx context.Context, in io.Reader, out io.Writer, program string, args ...string) error {
	command := exec.CommandContext(ctx, "docker", append([]string{"compose", "exec", "-T", "database", program}, args...)...) //nolint:gosec // our own arguments
	if _, err := exec.LookPath("docker"); err != nil {
		command = exec.CommandContext(ctx, program, args...) //nolint:gosec // our own arguments
		command.Env = append(os.Environ(), "PGSSLROOTCERT=system")
	}
	var problem bytes.Buffer
	command.Stdin, command.Stdout, command.Stderr = in, out, &problem
	if err := command.Run(); err != nil {
		return fmt.Errorf("%s: %w: %s", program, err, strings.TrimSpace(problem.String()))
	}
	return nil
}
