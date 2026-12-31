package database_test

import (
	"context"
	"testing"

	"github.com/agn1kobi/job-finder/internal/infrastructure/database"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func TestOpenTwiceKeepsTheData(t *testing.T) {
	ctx := context.Background()
	pool := testdb.New(t)
	if _, err := pool.Exec(ctx, `INSERT INTO emails (id, thread_id, sent_at, from_name, from_address, subject, body, raw)
		VALUES ('1', '1', now(), '', '', '', '', '{}')`); err != nil {
		t.Fatal(err)
	}
	again, err := database.Open(ctx, pool.Config().ConnString())
	if err != nil {
		t.Fatal(err)
	}
	defer again.Close()
	var emails int
	if err := again.QueryRow(ctx, "SELECT count(*) FROM emails").Scan(&emails); err != nil || emails != 1 {
		t.Errorf("got %d emails and %v, want 1", emails, err)
	}
}
