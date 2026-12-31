package inbox

import (
	"context"
	"fmt"
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/internal/infrastructure/gmail"
)

// Answers to applications come in Primary and Updates, but some land in
// Promotions, so their subject counts too.
const search = `-in:sent -in:drafts {category:primary category:updates subject:application subject:sollicitatie subject:gesolliciteerd}`

// Progress hears how many of the new emails are stored.
type Progress func(done, total int)

func Sync(ctx context.Context, client *http.Client, address string, store *Store, since time.Time, progress Progress) (int, error) {
	ids, err := gmail.ListIDs(ctx, client, address, fmt.Sprintf("after:%d %s", since.Unix(), search))
	if err != nil {
		return 0, err
	}
	ids, err = store.missing(ctx, ids)
	if err != nil {
		return 0, err
	}
	added := 0
	err = gmail.FetchMessages(ctx, client, address, ids, func(messages []gmail.Message) error {
		if err := store.save(ctx, messages); err != nil {
			return err
		}
		added += len(messages)
		progress(added, len(ids))
		return nil
	})
	return added, err
}
