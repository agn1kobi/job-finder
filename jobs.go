package main

import (
	"fmt"
	"net/http"
	"os"
	"time"
)

// showJobs is the jobs command: read the boards, drop what does not fit,
// print the best ones, and add them to the log when save is on.
func showJobs(client *http.Client, limit int, save bool) error {
	if limit < 1 {
		return fmt.Errorf("-n must be at least 1")
	}
	boards, err := ReadBoards(boardsPath)
	if err != nil {
		return err
	}
	if boards, err = allBoards(boards, foundPath); err != nil {
		return err
	}

	all, errs := FetchBoards(client, boards)
	for _, err := range errs {
		fmt.Fprintln(os.Stderr, "skipped", err)
	}
	// Open the log only now: reading the boards is slow, and saving an older
	// copy would undo what you clicked on the page in the meantime.
	log, err := OpenLog(logPath)
	if err != nil {
		return err
	}
	fits := Fitting(all)
	picked := PickMixed(fits, log.Entries(), limit)

	fmt.Printf("%d jobs on %d boards, %d fit, showing %d new ones\n\n",
		len(all), len(boards)-len(errs), len(fits), len(picked))
	for i, job := range picked {
		fmt.Printf("%2d. %s  %s: %s (%s)\n    %s\n",
			i+1, postedOn(job), job.Company, job.Role, job.Location, job.URL)
	}
	if !save || len(picked) == 0 {
		return nil
	}

	numbers := log.AddShown(picked, time.Now())
	if err := log.Save(logPath); err != nil {
		return err
	}
	fmt.Printf("\nAdded to %s as numbers %d to %d\n", logPath, numbers[0], numbers[len(numbers)-1])
	return nil
}

func postedOn(job Job) string {
	if job.PostedOn.IsZero() {
		return "no date"
	}
	return job.PostedOn.Format("2 Jan")
}

// Fitting keeps the technical jobs in the Netherlands.
func Fitting(jobs []Job) []Job {
	var fits []Job
	for _, job := range jobs {
		if InNetherlands(job) && IsWanted(job.Role) {
			fits = append(fits, job)
		}
	}
	return fits
}
