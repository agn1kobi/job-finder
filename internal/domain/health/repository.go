package health

import "context"

type Repository interface {
	Record(ctx context.Context, command Command, download func() (Result, error)) error
	History(ctx context.Context, command Command) (History, error)
	Histories(ctx context.Context) (map[Command]History, error)
}
