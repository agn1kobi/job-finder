package command

import (
	"context"
	"io"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/health"
	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

type Applications interface {
	Update(ctx context.Context, change func(*application.Log) error) error
	LinkEmails(ctx context.Context, updates []mail.Update) error
	Accept(ctx context.Context, emails []string) (*application.Application, error)
	Reject(ctx context.Context, emails []string) error
}

type Companies interface {
	Boards(ctx context.Context) ([]company.Board, error)
	Join(ctx context.Context, id, into string) error
}

type Jobs interface {
	Open(ctx context.Context) ([]vacancy.Job, error)
	Save(ctx context.Context, fetched []company.Fetched) error
}

type Emails interface {
	Missing(ctx context.Context, ids []string) ([]string, error)
	Save(ctx context.Context, messages []mail.Message) error
	AboutApplications(ctx context.Context) ([]mail.Email, error)
}

type Runs interface {
	Record(ctx context.Context, command health.Command, download func() (health.Result, error)) error
	History(ctx context.Context, command health.Command) (health.History, error)
}

// Gmail asks which emails are missing, and hands those over in parts, with how many there are in total.
type Gmail interface {
	Download(ctx context.Context, missing func(context.Context, []string) ([]string, error), save func(part []mail.Message, total int) error) error
}

type JobSites interface {
	FetchAll(boards []company.Board) []company.Fetched
}

type Backups interface {
	Make(ctx context.Context) (file io.ReadCloser, rows int, err error)
}
