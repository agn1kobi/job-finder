package query

import (
	"context"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

type Applications interface {
	Load(ctx context.Context) (*application.Log, error)
	Updates(ctx context.Context) ([]mail.Update, error)
	Texts(ctx context.Context, emails []string) (map[string]string, error)
	Emails(ctx context.Context, id string) ([]mail.Linked, error)
	CountEmails(ctx context.Context) (map[string]int, error)
}

type Companies interface {
	Find(ctx context.Context, id string) (company.Company, error)
	Similar(ctx context.Context, name string) ([]vacancy.Sponsor, error)
	GuessedWebsites(ctx context.Context) (map[string]string, error)
	Notes(ctx context.Context) ([]company.Note, error)
}

type Jobs interface {
	OpenAt(ctx context.Context, companyID string) ([]vacancy.Job, error)
	BrokenBoards(ctx context.Context) ([]company.Broken, error)
}

type Runs interface {
	Histories(ctx context.Context) (map[health.Command]health.History, error)
}
