package query

import (
	"cmp"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

// The answers have only plain values, so that who shows them does not need to know the domain.

type Application struct {
	ID, CompanyID, Company, Role string
	Link                         string
	GuessedWebsite               string // not sure to be of this company
	Note                         string
	Stage                        string
	NextStages                   []string
	FirstShown, DateApplied      string
	AppliedAt                    string // empty when only the day is known
	DaysWaiting                  *int   // nil when it does not wait for an answer
	WaitsLong                    bool
	Emails                       int
	Duplicates                   int

	// Only for a job to apply to: what you already have at that company.
	StagesThere                          []string
	SimilarID, SimilarRole, SimilarStage string
}

const longWait = 30

func answerApplication(row *application.Application, now time.Time) Application {
	shown := Application{
		ID: row.ID, CompanyID: row.CompanyID, Company: row.Company, Role: row.Role, Link: row.Address(), Note: row.Note,
		Stage: string(row.Stage), FirstShown: row.FirstShown, DateApplied: row.DateApplied, AppliedAt: row.AppliedAt,
	}
	for _, stage := range row.NextStages() {
		shown.NextStages = append(shown.NextStages, string(stage))
	}
	if days := application.DaysWaiting(row, now); days >= 0 {
		shown.DaysWaiting = &days
		shown.WaitsLong = row.Stage == application.Applied && days >= longWait
	}
	return shown
}

func (shown *Application) addOthers(row *application.Application, log *application.Log) {
	if row.Stage != application.ToApply {
		return
	}
	for _, other := range log.OthersAt(row) {
		if other.Stage != application.ToApply {
			shown.StagesThere = append(shown.StagesThere, string(other.Stage))
		}
	}
	if similar := log.LooksLike(row); similar != nil {
		shown.SimilarID, shown.SimilarRole, shown.SimilarStage = similar.ID, similar.Role, string(similar.Stage)
	}
}

type Email struct {
	ID      string
	SentAt  time.Time
	From    string
	Subject string
	Result  string
}

func answerEmail(update mail.Update) Email {
	email := update.Email
	return Email{email.ID, email.Date.UTC(), cmp.Or(email.FromName, email.FromAddress), email.Subject, string(update.Result)}
}

type History struct {
	Application Application
	Duplicates  []Application
	Emails      []Email
}

type State struct {
	Role        string
	Stage       string
	DateApplied string
}

func answerState(row application.Application) State {
	return State{row.Role, string(row.Stage), row.DateApplied}
}

type ProposalEmail struct {
	Email
	Text string
}

type Proposal struct {
	ApplicationID, Company, Role string
	Before                       *State // nil for an application that is not in the list yet
	After                        State
	Emails                       []ProposalEmail
}

func answerProposal(change *application.Change, texts map[string]string) Proposal {
	shown := Proposal{ApplicationID: change.After.ID, Company: change.After.Company, Role: change.After.Role, After: answerState(*change.After)}
	if !change.IsNew() {
		before := answerState(change.Before)
		shown.Before = &before
	}
	for _, update := range change.Updates {
		shown.Emails = append(shown.Emails, ProposalEmail{answerEmail(update), texts[update.Email.ID]})
	}
	return shown
}

// EmailNews is what the emails say. It is not clear which application the unmatched ones are about.
type EmailNews struct {
	Proposals []Proposal
	Unmatched []UnmatchedEmail
}

type UnmatchedEmail struct {
	Email
	Company, Role string
	Applications  []string // the ids of those at that company
}

func answerUnmatched(update mail.Update, atCompany []*application.Application) UnmatchedEmail {
	shown := UnmatchedEmail{Email: answerEmail(update), Company: update.Company, Role: update.Role, Applications: []string{}}
	for _, row := range atCompany {
		shown.Applications = append(shown.Applications, row.ID)
	}
	return shown
}

type Freshness struct {
	Text string
	Bad  bool
}

func answerFreshness(report []health.Status) (shown []Freshness) {
	for _, status := range report {
		shown = append(shown, Freshness(status))
	}
	return shown
}

type Status struct {
	Health   []Freshness
	Proposed int
}

type JobsPage struct {
	Address string
	ReadAt  *time.Time // nil when it was never read
	Jobs    int
	Problem string
	Since   *time.Time
}

func answerJobsPage(found company.Company) *JobsPage {
	if !found.HasPage() {
		return nil
	}
	page := &JobsPage{Address: found.Address()}
	if read := found.Read; read != nil {
		page.ReadAt, page.Jobs, page.Problem, page.Since = &read.At, read.Jobs, read.Problem, read.Since()
	}
	return page
}

type Job struct{ ID, Role, Link, Location, PostedOn string }

func answerJob(job vacancy.Job) Job {
	posted := ""
	if !job.PostedOn.IsZero() {
		posted = job.PostedOn.Format(time.DateOnly)
	}
	return Job{job.ID, job.Role, job.URL, job.Location, posted}
}

type Sponsor struct{ ID, Name, KvK string }

type Company struct {
	Sponsor
	OtherNames     []string
	OnRegister     bool
	Website        string
	WebsiteIsGuess bool
	Note           string
	LookedAt       *time.Time
	NeedsCheck     bool
	JobsPage       *JobsPage
	Jobs           []Job
	Applications   []Application
	Similar        []Sponsor // on the register, when this one is not
}

func answerCompany(found company.Company) Company {
	return Company{
		Sponsor: Sponsor(found.Sponsor), OtherNames: found.OtherNames, OnRegister: found.OnRegister, Website: found.Website, WebsiteIsGuess: found.WebsiteIsGuess(),
		Note: found.Note, LookedAt: found.LookedAt, NeedsCheck: found.NeedsCheck(), JobsPage: answerJobsPage(found),
	}
}

type CompanyList struct {
	All, Mine, Broken, ToCheck int
	Companies                  []Company // their jobs are only those that fit and are not in the list yet
}
