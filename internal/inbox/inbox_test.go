package inbox

import (
	"context"
	"encoding/base64"
	"fmt"
	"net/http"
	"path"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/infrastructure/repository"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

type fakeGmail struct {
	subjects  map[string]string
	lock      sync.Mutex
	downloads map[string]int
}

func (g *fakeGmail) client() *http.Client {
	return &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		id := path.Base(r.URL.Path)
		if id == "messages" {
			var ids []string
			for id := range g.subjects {
				ids = append(ids, fmt.Sprintf(`{"id": %q}`, id))
			}
			fmt.Fprintf(w, `{"messages": [%s]}`, strings.Join(ids, ","))
			return
		}
		g.lock.Lock()
		g.downloads[id]++
		g.lock.Unlock()
		fmt.Fprintf(w, `{"threadId": "t", "internalDate": "1796725434000", "payload": {"mimeType": "text/plain",
			"headers": [{"name": "Subject", "value": %q}, {"name": "From", "value": "Example <jobs@example.com>"}],
			"body": {"data": %q}}}`, g.subjects[id], base64.URLEncoding.EncodeToString([]byte("zero \x00 and old \xe9")))
	})}
}

func TestSyncDownloadsEachEmailOnce(t *testing.T) {
	ctx := context.Background()
	store := repository.NewEmails(testdb.New(t))
	gmail := &fakeGmail{subjects: map[string]string{"a": "Your application", "b": "Lunch?"}, downloads: map[string]int{}}

	for _, want := range []int{2, 0} {
		if added, err := Sync(ctx, gmail.client(), "https://gmail.example", store, time.Time{}, func(int, int) {}); err != nil || added != want {
			t.Fatalf("added %d and %v, want %d", added, err, want)
		}
	}
	gmail.subjects["c"] = "Je sollicitatie"
	if added, err := Sync(ctx, gmail.client(), "https://gmail.example", store, time.Time{}, func(int, int) {}); err != nil || added != 1 {
		t.Fatalf("added %d and %v, want 1", added, err)
	}
	for id, times := range gmail.downloads {
		if times != 1 {
			t.Errorf("email %s was downloaded %d times", id, times)
		}
	}
}

func TestAboutApplications(t *testing.T) {
	ctx := context.Background()
	store := repository.NewEmails(testdb.New(t))
	day := func(d int) time.Time { return time.Date(2026, 12, d, 12, 0, 0, 0, time.UTC) }
	var messages []mail.Message
	for i, email := range []mail.Email{
		{Subject: "Je sollicitatie", Date: day(9)},
		{Subject: "Hello", Body: "Thank you for applying.", FromName: "Example", FromAddress: "jobs@example.com", Date: day(5)},
		{Subject: "Lunch?", Date: day(6)},
		{Subject: "Jobs you applied for", FromAddress: "jobalerts-noreply@linkedin.com", Date: day(7)},
	} {
		email.ID = fmt.Sprint(i)
		messages = append(messages, mail.Message{Email: email, Raw: []byte("{}")})
	}
	if err := store.Save(ctx, messages); err != nil {
		t.Fatal(err)
	}
	got, err := store.AboutApplications(ctx)
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 2 || got[0].Body != "Thank you for applying." || got[0].FromName != "Example" || got[1].Subject != "Je sollicitatie" {
		t.Errorf("got %+v, want the email of day 5 and then day 9", got)
	}
}

func TestSyncTellsItsProgress(t *testing.T) {
	gmail := &fakeGmail{subjects: map[string]string{"a": "Your application", "b": "Lunch?"}, downloads: map[string]int{}}
	var got []int
	_, err := Sync(context.Background(), gmail.client(), "https://gmail.example", repository.NewEmails(testdb.New(t)), time.Time{}, func(done, total int) {
		got = append(got, done, total)
	})
	if err != nil || fmt.Sprint(got) != "[2 2]" {
		t.Errorf("got %v and %v", got, err)
	}
}
