package application

import (
	"context"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

type Repository interface {
	Load(ctx context.Context) (*Log, error)
	Update(ctx context.Context, change func(*Log) error) error

	// ReadEmails does Log.Read with all emails, and remembers which email is about which application.
	ReadEmails(ctx context.Context, updates []mail.Update) error
	Place(ctx context.Context, email string, place func(*Log, mail.Update) (*Application, error)) (*Application, error)
	Ignore(ctx context.Context, email string) error

	Unclear(ctx context.Context) ([]mail.Update, error)
	Emails(ctx context.Context, id string) ([]mail.Linked, error)
	CountEmails(ctx context.Context) (map[string]int, error)
}
