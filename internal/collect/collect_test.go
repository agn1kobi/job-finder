package collect

import (
	"bytes"
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"path"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func gmailWithOneEmail(w http.ResponseWriter, r *http.Request) {
	if path.Base(r.URL.Path) == "messages" {
		fmt.Fprint(w, `{"messages": [{"id": "a"}]}`)
		return
	}
	body := base64.URLEncoding.EncodeToString([]byte("Thank you for applying."))
	fmt.Fprintf(w, `{"threadId": "t", "internalDate": "1796725434000", "payload": {"mimeType": "text/plain", "headers": [
		{"name": "Subject", "value": "Your application for Data Engineer"}, {"name": "From", "value": "jobs@example.com"}], "body": {"data": %q}}}`, body)
}

func ignore(int, int) {}

func newCollector(t *testing.T) *Collector {
	t.Helper()
	return &Collector{Pool: testdb.New(t), GmailURL: "https://gmail.example", Gmail: func(context.Context) (*http.Client, error) {
		return &http.Client{Transport: fakeweb.Func(gmailWithOneEmail)}, nil
	}}
}

func emailStatus(t *testing.T, c *Collector) string {
	t.Helper()
	report, err := health.NewStore(c.Pool).Report(context.Background(), time.Now())
	if err != nil {
		t.Fatal(err)
	}
	return report[0].Text
}

func TestEmailCountsWhatIsNew(t *testing.T) {
	if added, err := newCollector(t).Email(context.Background(), ignore); err != nil || added != 1 {
		t.Errorf("got %d and %v, want 1", added, err)
	}
}

func TestEmailIsRecorded(t *testing.T) {
	c := newCollector(t)
	if _, err := c.Email(context.Background(), ignore); err != nil {
		t.Fatal(err)
	}
	if got := emailStatus(t, c); got != "Email: just updated" {
		t.Errorf("got %q", got)
	}
}

func TestEmailIsLinkedToItsApplication(t *testing.T) {
	c := newCollector(t)
	if _, err := c.Email(context.Background(), ignore); err != nil {
		t.Fatal(err)
	}
	updates, err := applog.NewStore(c.Pool).Updates(context.Background())
	if err != nil || len(updates) != 1 || updates[0].Role != "Data Engineer" {
		t.Errorf("got %+v and %v", updates, err)
	}
}

func TestAnEndedSignInIsRecorded(t *testing.T) {
	c := newCollector(t)
	ended := errors.New("sign in again")
	c.Gmail = func(context.Context) (*http.Client, error) { return nil, ended }
	if _, err := c.Email(context.Background(), ignore); !errors.Is(err, ended) {
		t.Fatalf("got %v", err)
	}
	if got := emailStatus(t, c); !strings.Contains(got, "The last try failed: sign in again") {
		t.Errorf("got %q", got)
	}
}

func TestBackupIsAPostgresFile(t *testing.T) {
	var file bytes.Buffer
	if err := newCollector(t).Backup(context.Background(), &file); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(file.String(), "PGDMP") {
		t.Errorf("got %d bytes that pg_restore cannot read", file.Len())
	}
}
