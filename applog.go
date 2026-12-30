package main

import "io"

// ParseLog is step 2a. It reads application-log.csv and returns its rows
// without the heading. Commas inside "quotes" belong to the value.
func ParseLog(file io.Reader) ([]LogEntry, error) {
	return nil, errNotSolved
}

// IsSeen is step 2b. It is true when the job must not be shown again:
// the same company and role are in the log, or the company has a row
// with status "exclude" or "already applied".
// Ignore upper/lower case and spaces at the ends.
func IsSeen(job Job, log []LogEntry) bool {
	return false // not solved yet
}
