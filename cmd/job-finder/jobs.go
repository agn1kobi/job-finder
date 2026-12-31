package main

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/collect"
	"github.com/agn1kobi/job-finder/internal/joblist"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func fetchJobs(ctx context.Context, collector *collect.Collector) error {
	counts, err := collector.Jobs(ctx)
	if err == nil {
		fmt.Printf("%s  %d jobs stored, %d boards could not be read\n", time.Now().Format(time.DateTime), counts.Found, counts.Failed)
	}
	return err
}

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
