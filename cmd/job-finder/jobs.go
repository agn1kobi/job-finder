package main

import (
	"context"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

// showJobs is the jobs command: read the boards, drop what does not fit,
// print the best ones, and add them to the log when save is on.
func showJobs(ctx context.Context, client *http.Client, pool *pgxpool.Pool, limit int, save bool) error {
	if limit < 1 {
		return fmt.Errorf("-n must be at least 1")
	}
	boards, err := board.ReadList(boardsPath)
	if err != nil {
		return err
	}
	found, err := search.NewStore(pool).Boards(ctx)
	if err != nil {
		return err
	}
	boards = append(boards, found...)

	var all []vacancy.Job
	var errs []error
	err = health.NewStore(pool).Record(ctx, health.Jobs, func() (health.Result, error) {
		all, errs = board.FetchAll(client, boards)
		return health.Result{Found: len(all), Failed: len(errs)}, nil
	})
	if err != nil {
		return err
	}
	for _, err := range errs {
		fmt.Fprintln(os.Stderr, "skipped", err)
	}
	fits := vacancy.Fitting(all)
	picked, err := pickJobs(ctx, applog.NewStore(pool), fits, limit, save)
	if err != nil {
		return err
	}

	fmt.Printf("%d jobs on %d boards, %d fit, showing %d new ones\n\n",
		len(all), len(boards)-len(errs), len(fits), len(picked))
	for i, job := range picked {
		fmt.Printf("%2d. %s  %s: %s (%s)\n    %s\n",
			i+1, postedOn(job), job.Company, job.Role, job.Location, job.URL)
	}
	if save && len(picked) > 0 {
		fmt.Printf("\nAdded %d jobs to your applications\n", len(picked))
	}
	return nil
}

// pickJobs chooses the jobs to show, and adds them to the log when save is on.
func pickJobs(ctx context.Context, store *applog.Store, fits []vacancy.Job, limit int, save bool) (picked []vacancy.Job, err error) {
	if !save {
		log, err := store.Load(ctx)
		if err != nil {
			return nil, err
		}
		return applog.PickMixed(fits, log.Entries(), limit), nil
	}
	err = store.Update(ctx, func(log *applog.Log) error {
		picked = applog.PickMixed(fits, log.Entries(), limit)
		log.AddShown(picked, time.Now())
		return nil
	})
	return picked, err
}

func postedOn(job vacancy.Job) string {
	if job.PostedOn.IsZero() {
		return "no date"
	}
	return job.PostedOn.Format("2 Jan")
}
