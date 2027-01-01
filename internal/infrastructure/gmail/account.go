package gmail

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

// Answers to applications come in Primary and Updates, but some land in
// Promotions, so their subject counts too.
const search = `-in:sent -in:drafts -in:spam {category:primary category:updates subject:application subject:sollicitatie subject:gesolliciteerd}`

type Account struct {
	Connect func(context.Context) (*http.Client, error)
	Address string
	Since   time.Time
}

func (a *Account) Download(ctx context.Context, missing func(context.Context, []string) ([]string, error), save func(part []mail.Message, total int) error) error {
	client, err := a.Connect(ctx)
	if err != nil {
		return err
	}
	ids, err := listIDs(ctx, client, a.Address, fmt.Sprintf("after:%d %s", a.Since.Unix(), search))
	if err != nil {
		return err
	}
	if ids, err = missing(ctx, ids); err != nil {
		return err
	}
	return fetchMessages(ctx, client, a.Address, ids, func(part []mail.Message) error { return save(part, len(ids)) })
}
