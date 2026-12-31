package main

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/backup"
	"github.com/agn1kobi/job-finder/internal/health"
)

// makeBackup is the backup command. The backups are not in the folder of the
// project, so that deleting that folder does not delete them too.
func makeBackup(ctx context.Context, pool *pgxpool.Pool) error {
	home, err := os.UserHomeDir()
	if err != nil {
		return err
	}
	folder := filepath.Join(home, ".local", "share", "job-finder", "backups")
	return health.NewStore(pool).Record(ctx, health.Backup, func() (health.Result, error) {
		rows, err := backup.Make(ctx, pool, folder, time.Now())
		if err == nil {
			fmt.Printf("%s  backup of %d rows made and tested, in %s\n", time.Now().Format(time.DateTime), rows, folder)
		}
		return health.Result{Found: rows}, err
	})
}
