package mail

import "context"

type Repository interface {
	Missing(ctx context.Context, ids []string) ([]string, error)
	Save(ctx context.Context, messages []Message) error
	AboutApplications(ctx context.Context) ([]Email, error)
}

// Inbox asks which emails are missing, and hands those over in parts, with how many there are in total.
type Inbox interface {
	Download(ctx context.Context, missing func(context.Context, []string) ([]string, error), save func(part []Message, total int) error) error
}
