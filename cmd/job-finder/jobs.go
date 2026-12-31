package main

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/search"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

// fetchJobs is the fetch command: read all boards and store their jobs. The
// other commands only look at what is stored, because this takes a minute. It
// then adds the best new ones to the log, at most add.
func fetchJobs(ctx context.Context, client *http.Client, pool *pgxpool.Pool, add int) error {
	if err := storeJobs(ctx, client, pool); err != nil || add == 0 {
		return err
	}
	jobs, err := joblist.NewStore(pool).Open(ctx)
	if err != nil {
		return err
	}
	added, err := pickJobs(ctx, applog.NewStore(pool), vacancy.Fitting(jobs), add, true)
	fmt.Printf("%d new jobs added under \"to apply\"\n", len(added))
	return err
}

func storeJobs(ctx context.Context, client *http.Client, pool *pgxpool.Pool) error {
	boards, err := board.ReadList(boardsPath)
	if err != nil {
		return err
	}
	found, err := search.NewStore(pool).Boards(ctx)
	if err != nil {
		return err
	}
	boards = append(boards, found...)
	return health.NewStore(pool).Record(ctx, health.Fetch, func() (health.Result, error) {
		results := board.FetchAll(client, boards)
		counts := countJobs(results)
		if counts.Failed == len(boards) {
			return counts, errors.New("no board could be read: does the internet work?")
		}
		fmt.Printf("%s  %d jobs on %d boards stored, %d boards could not be read\n",
			time.Now().Format(time.DateTime), counts.Found, len(boards)-counts.Failed, counts.Failed)
		return counts, joblist.NewStore(pool).Save(ctx, results)
	})
}

// countJobs also prints which boards failed.
func countJobs(results []board.Result) (counts health.Result) {
	for _, result := range results {
		counts.Found += len(result.Jobs)
		if result.Err != nil {
			counts.Failed++
			fmt.Fprintf(os.Stderr, "skipped %s: %v\n", result.Board.Sponsor.Name, result.Err)
		}
	}
	return counts
}

// showJobs is the jobs command: take the stored jobs, drop what does not fit,
// print the best ones, and add them to the log when save is on.
func showJobs(ctx context.Context, pool *pgxpool.Pool, limit int, save bool) error {
	if limit < 1 {
		return fmt.Errorf("-n must be at least 1")
	}
	all, err := joblist.NewStore(pool).Open(ctx)
	if err != nil {
		return err
	}
	if len(all) == 0 {
		return errors.New("no jobs stored yet: run the fetch command first")
	}
	fits := vacancy.Fitting(all)
	picked, err := pickJobs(ctx, applog.NewStore(pool), fits, limit, save)
	if err != nil {
		return err
	}
	fmt.Printf("%d open jobs, %d fit, showing %d new ones\n\n", len(all), len(fits), len(picked))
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
