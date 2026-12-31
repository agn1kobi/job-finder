package inbox

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/internal/mail"
)

// Answers to applications come in Primary and Updates, but some land in
// Promotions, so their subject counts too.
const search = `-in:sent -in:drafts {category:primary category:updates subject:application subject:sollicitatie subject:gesolliciteerd}`

func Sync(ctx context.Context, client *http.Client, address string, store *Store, since time.Time) (int, error) {
	ids, err := mail.ListIDs(client, address, fmt.Sprintf("after:%d %s", since.Unix(), search))
	if err != nil {
		return 0, err
	}
	ids, err = store.missing(ctx, ids)
	if err != nil {
		return 0, err
	}
	added := 0
	err = mail.FetchMessages(client, address, ids, func(messages []mail.Message) error {
		added += len(messages)
		return store.save(ctx, messages)
	})
	return added, err
}
