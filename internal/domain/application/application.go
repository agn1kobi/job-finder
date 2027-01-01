package application

import (
	"cmp"
	"errors"
	"regexp"
	"slices"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

// Dates are text like 2026-12-30, so < compares them. Empty means unknown.
type Application struct {
	ID          string
	Company     string
	Role        string
	CompanyID   string
	JobID       string
	Link        string
	PostedOn    string // of its job, empty when the website does not say
	FirstShown  string
	Stage       Stage
	StageAt     string
	DateApplied string
	AppliedAt   string // the exact moment, when it is known
	Note        string
	OriginalID  string // of the job that this one is a duplicate of
}

type Entry struct {
	Company string
	Role    string
	Link    string
}

type Log struct {
	Applications []*Application
	OtherNames   map[string][]string // by the id of the company

	names map[string]vacancy.CompanyName
}

func (log *Log) companyNames(row *Application) []string {
	return append([]string{row.Company}, log.OtherNames[row.CompanyID]...)
}

var address = regexp.MustCompile(`https?://\S+`)

// Address is where the job is. An application without a job of ours can have it in the note.
func (row *Application) Address() string {
	return cmp.Or(row.Link, address.FindString(row.Note))
}

func (log *Log) Entries() []Entry {
	var entries []Entry
	for _, row := range log.Applications {
		for _, name := range log.companyNames(row) {
			entries = append(entries, Entry{Company: name, Role: row.Role, Link: row.Address()})
		}
	}
	return entries
}

func (log *Log) AddShown(jobs []vacancy.Job, today time.Time) {
	for _, job := range jobs {
		log.Applications = append(log.Applications, &Application{
			Company: job.Company, Role: job.Role, CompanyID: job.CompanyID, JobID: job.ID, Link: job.URL,
			FirstShown: today.Format(time.DateOnly), Stage: ToApply,
		})
	}
}

// IsSeen also knows a job by its address, because some companies show the jobs of another one.
// Only the link is not enough: some companies have one address for all their jobs.
func IsSeen(job vacancy.Job, log []Entry) bool {
	return slices.ContainsFunc(log, func(entry Entry) bool {
		return vacancy.SameRole(job.Role, entry.Role) &&
			(job.URL != "" && job.URL == entry.Link || vacancy.SameCompany(job.Company, entry.Company) || vacancy.IsAddressOf(job.URL, entry.Company))
	})
}

var ErrNotFound = errors.New("this application does not exist")

func (log *Log) Find(id string) (*Application, error) {
	for _, app := range log.Applications {
		if app.ID == id {
			return app, nil
		}
	}
	return nil, ErrNotFound
}
