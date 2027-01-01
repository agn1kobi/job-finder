package command

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"path"
	"strings"
	"sync"
	"testing"

	"github.com/agn1kobi/job-finder/internal/infrastructure/gmail"
)

type fakeGmail struct {
	subjects  map[string]string
	lock      sync.Mutex
	downloads map[string]int
}

func (g *fakeGmail) account() *gmail.Account {
	return gmailAt(func(w http.ResponseWriter, r *http.Request) {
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
	})
}

func TestCheckEmailDownloadsEachEmailOnce(t *testing.T) {
	c := newCommands(t)
	inbox := &fakeGmail{subjects: map[string]string{"a": "Your application", "b": "Lunch?"}, downloads: map[string]int{}}
	c.Inbox = inbox.account()
	for _, want := range []int{2, 0} {
		if added, err := c.CheckEmail(ctx, ignore); err != nil || added != want {
			t.Fatalf("added %d and %v, want %d", added, err, want)
		}
	}
	inbox.subjects["c"] = "Je sollicitatie"
	if added, err := c.CheckEmail(ctx, ignore); err != nil || added != 1 {
		t.Fatalf("added %d and %v, want 1", added, err)
	}
	for id, times := range inbox.downloads {
		if times != 1 {
			t.Errorf("email %s was downloaded %d times", id, times)
		}
	}
}

func TestCheckEmailTellsItsProgress(t *testing.T) {
	c := newCommands(t)
	c.Inbox = (&fakeGmail{subjects: map[string]string{"a": "Your application", "b": "Lunch?"}, downloads: map[string]int{}}).account()
	var got []int
	_, err := c.CheckEmail(ctx, func(done, total int) error { got = append(got, done, total); return nil })
	if err != nil || fmt.Sprint(got) != "[2 2]" {
		t.Errorf("got %v and %v", got, err)
	}
}
