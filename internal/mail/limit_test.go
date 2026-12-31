package mail

import (
	"fmt"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

// limitedGmail has the given number of emails and refuses more than 100 in one
// minute, like Google does. It counts what it refused.
func limitedGmail(emails int, refused *int) *http.Client {
	var (
		lock  sync.Mutex // guards given and refused: requests come at the same time
		given []time.Time
	)
	return &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/messages") {
			ids := make([]string, emails)
			for i := range ids {
				ids[i] = fmt.Sprintf(`{"id": "%d"}`, i)
			}
			fmt.Fprintf(w, `{"messages": [%s]}`, strings.Join(ids, ","))
			return
		}
		lock.Lock()
		defer lock.Unlock()
		given = slices.DeleteFunc(given, func(at time.Time) bool { return time.Since(at) >= time.Minute })
		if len(given) == 100 {
			*refused++
			w.WriteHeader(http.StatusForbidden)
			fmt.Fprint(w, `{"error": {"message": "Too fast", "errors": [{"reason": "rateLimitExceeded"}]}}`)
			return
		}
		given = append(given, time.Now())
		fmt.Fprint(w, `{"internalDate": "1796725434000", "payload": {}}`)
	})}
}

// The clock in a synctest is fake, so the minutes of waiting take no time.
func TestFetchEmailsRespectsTheLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		refused := 0
		client := limitedGmail(230, &refused)
		read := func() {
			t.Helper()
			emails, err := FetchEmails(client, "https://gmail.example", "anything")
			if err != nil || len(emails) != 230 {
				t.Fatalf("got %d emails and %v, want 230", len(emails), err)
			}
		}
		read()
		if refused != 0 {
			t.Errorf("one run was refused %d times, want 0", refused)
		}
		// The limit still counts the end of the first run, so this must wait
		// and ask again.
		read()
		if refused == 0 {
			t.Error("the second run was never refused, so this does not test the retry")
		}
	})
}

func TestARealRefusalIsNotRepeated(t *testing.T) {
	asked := 0
	client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		asked++
		w.WriteHeader(http.StatusForbidden)
		fmt.Fprint(w, `{"error": {"message": "Gmail API has not been used", "errors": [{"reason": "accessNotConfigured"}]}}`)
	})}
	_, err := FetchEmails(client, "https://gmail.example", "anything")
	if err == nil || !strings.Contains(err.Error(), "Gmail API has not been used") {
		t.Errorf("got %v, want the reason from Google", err)
	}
	if asked != 1 {
		t.Errorf("asked %d times, want 1", asked)
	}
}
