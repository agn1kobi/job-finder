package application

import (
	"context"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

type Repository interface {
	Load(ctx context.Context) (*Log, error)
	Update(ctx context.Context, change func(*Log) error) error

	LinkEmails(ctx context.Context, updates []mail.Update) error
	Accept(ctx context.Context, emails []string) (*Application, error)
	Place(ctx context.Context, email string, place func(*Log, mail.Update) (*Application, error)) (*Application, error)
	Reject(ctx context.Context, emails []string) error

	Updates(ctx context.Context) ([]mail.Update, error)
	Texts(ctx context.Context, emails []string) (map[string]string, error)
	Emails(ctx context.Context, id string) ([]mail.Linked, error)
	CountEmails(ctx context.Context) (map[string]int, error)
}
