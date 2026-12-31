package gmail

import (
	"context"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"slices"
	"strings"
	"sync"
	"testing"
	"testing/synctest"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func limitedGmail(emails int, refused *int) *http.Client {
	var (
		lock  sync.Mutex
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

func TestFetchRespectsTheLimit(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		refused := 0
		client := limitedGmail(230, &refused)
		read := func() {
			t.Helper()
			emails, err := fetchAll(client, "https://gmail.example")
			if err != nil || len(emails) != 230 {
				t.Fatalf("got %d emails and %v, want 230", len(emails), err)
			}
		}
		read()
		if refused != 0 {
			t.Errorf("one run was refused %d times, want 0", refused)
		}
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
	_, err := fetchAll(client, "https://gmail.example")
	if err == nil || !strings.Contains(err.Error(), "Gmail API has not been used") {
		t.Errorf("got %v, want the reason from Google", err)
	}
	if asked != 1 {
		t.Errorf("asked %d times, want 1", asked)
	}
}

func fetchAll(client *http.Client, address string) ([]mail.Email, error) {
	ids, err := ListIDs(context.Background(), client, address, "anything")
	if err != nil {
		return nil, err
	}
	var emails []mail.Email
	err = FetchMessages(context.Background(), client, address, ids, func(messages []mail.Message) error {
		for _, message := range messages {
			emails = append(emails, message.Email)
		}
		return nil
	})
	return emails, err
}

func TestADeletedEmailIsSkipped(t *testing.T) {
	client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case strings.HasSuffix(r.URL.Path, "/messages"):
			fmt.Fprint(w, `{"messages": [{"id": "gone"}, {"id": "here"}]}`)
		case strings.HasSuffix(r.URL.Path, "/gone"):
			w.WriteHeader(http.StatusNotFound)
		default:
			fmt.Fprint(w, `{"internalDate": "1796725434000", "payload": {}}`)
		}
	})}
	if emails, err := fetchAll(client, "https://gmail.example"); err != nil || len(emails) != 1 {
		t.Errorf("got %d emails and %v, want 1", len(emails), err)
	}
}

func TestFetchKeepsWhatItReadWhenTimeIsUp(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx, stop := context.WithTimeout(context.Background(), 90*time.Second)
		defer stop()
		refused, saved := 0, 0
		err := FetchMessages(ctx, limitedGmail(0, &refused), "https://gmail.example", make([]string, 300), func(messages []mail.Message) error {
			saved += len(messages)
			return nil
		})
		if !errors.Is(err, context.DeadlineExceeded) || saved != 2*emailsPerMinute {
			t.Errorf("saved %d and got %v", saved, err)
		}
	})
}

func TestFetchReadsEveryPage(t *testing.T) {
	html := base64.URLEncoding.EncodeToString([]byte("<style>p {}</style><p>Hello</p><p>Thanks</p>"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path != "/messages":
			fmt.Fprintf(w, `{"internalDate": "1796725434000", "payload": {"mimeType": "multipart/alternative",
				"headers": [{"name": "From", "value": "\"Example Jobs\" <jobs@example.com>"}, {"name": "Subject", "value": %q}],
				"parts": [{"mimeType": "text/plain", "body": {"data": "SGk"}}, {"mimeType": "text/html", "body": {"data": %q}}]}}`, r.URL.Path, html)
		case r.URL.Query().Get("pageToken") == "":
			fmt.Fprint(w, `{"messages": [{"id": "a"}, {"id": "b"}], "nextPageToken": "2"}`)
		default:
			fmt.Fprint(w, `{"messages": [{"id": "c"}]}`)
		}
	}))
	defer server.Close()

	emails, err := fetchAll(server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(emails) != 3 {
		t.Fatalf("got %d emails, want 3", len(emails))
	}
	want := mail.Email{ID: "c", FromName: "Example Jobs", FromAddress: "jobs@example.com", Subject: "/messages/c", Body: "Hello Thanks", Date: time.UnixMilli(1796725434000)}
	if emails[2] != want {
		t.Errorf("\n got %+v\nwant %+v", emails[2], want)
	}
}
