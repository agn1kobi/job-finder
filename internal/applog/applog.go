package applog

import (
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/vacancy"
)

// Dates are text like 2026-12-30, so < compares them. Empty means unknown.
type Application struct {
	ID          int64
	Company     string
	Role        string
	KvK         string
	FirstShown  string
	Status      string
	DateApplied string
	Note        string
	Result      string
	ResultDate  string
	ResultAt    string
}

type Entry struct {
	Company string
	Role    string
	Status  string
}

type Log struct {
	Applications []*Application

	names map[string]vacancy.CompanyName
}

func (log *Log) Entries() []Entry {
	var entries []Entry
	for _, row := range log.Applications {
		entries = append(entries, Entry{Company: row.Company, Role: row.Role, Status: row.Status})
	}
	return entries
}

func (log *Log) AddShown(jobs []vacancy.Job, today time.Time) {
	for _, job := range jobs {
		log.Applications = append(log.Applications, &Application{
			Company: job.Company, Role: job.Role, KvK: job.KvK, Note: job.URL,
			FirstShown: today.Format(time.DateOnly), Status: "to apply",
		})
	}
}

func IsSeen(job vacancy.Job, log []Entry) bool {
	return slices.ContainsFunc(log, func(entry Entry) bool {
		if !vacancy.SameCompany(job.Company, entry.Company) {
			return false
		}
		return entry.Status == "exclude" || entry.Status == "already applied" ||
			vacancy.SameRole(job.Role, entry.Role)
	})
}
