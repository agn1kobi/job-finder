// Package applog keeps the application log: the jobs you saw and applied to,
// and what came of them.
package applog

import (
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/vacancy"
)

// Application is a job you may apply to, or a note about a company. Dates are
// text like 2026-12-30, or empty when unknown: that way < compares them.
type Application struct {
	ID          int64 // 0 until it is saved
	Company     string
	Role        string
	KvK         string
	FirstShown  string
	Status      string
	DateApplied string
	Note        string
	Result      string
	ResultDate  string
	ResultAt    string // the exact time, like 2026-12-30T15:04:05Z, empty when unknown
}

// Entry is the part of an application that IsSeen needs.
type Entry struct {
	Company string
	Role    string
	Status  string
}

// Log is all applications. Changing it changes nothing in the database: see
// Store.Update for that.
type Log struct {
	Applications []*Application

	names map[string]vacancy.CompanyName // see nameOf
}

// Entries returns the part of each application that IsSeen needs.
func (log *Log) Entries() []Entry {
	var entries []Entry
	for _, row := range log.Applications {
		entries = append(entries, Entry{Company: row.Company, Role: row.Role, Status: row.Status})
	}
	return entries
}

// AddShown adds jobs as "to apply".
func (log *Log) AddShown(jobs []vacancy.Job, today time.Time) {
	for _, job := range jobs {
		log.Applications = append(log.Applications, &Application{
			Company: job.Company, Role: job.Role, KvK: job.KvK, Note: job.URL,
			FirstShown: today.Format(time.DateOnly), Status: "to apply",
		})
	}
}

// IsSeen is true when the job must not be shown again: the same company and
// role are in the log, or the company has a row with status "exclude" or
// "already applied".
func IsSeen(job vacancy.Job, log []Entry) bool {
	return slices.ContainsFunc(log, func(entry Entry) bool {
		if !vacancy.SameCompany(job.Company, entry.Company) {
			return false
		}
		return entry.Status == "exclude" || entry.Status == "already applied" ||
			vacancy.SameRole(job.Role, entry.Role)
	})
}
