package mail

import (
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/mail"
	"net/url"
	"os"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"
)

// GmailURL is the address of the Gmail API, for ListIDs and FetchMessages.
const GmailURL = "https://gmail.googleapis.com/gmail/v1/users/me"

// Email is one message, with only the parts we need.
type Email struct {
	ID          string // from Gmail
	FromName    string
	FromAddress string
	Subject     string
	Body        string
	Date        time.Time
}

// Google allows 6,000 units a minute for each user, and one full email costs
// 60. That is 100 emails a minute, so stay a little below it.
const emailsPerMinute = 90

// Message is an email as Gmail has it. Raw is Google's whole answer, so that
// we can read it better later without asking Google again.
type Message struct {
	ThreadID string
	Email    Email
	Raw      json.RawMessage
}

// FetchMessages downloads messages and hands them to save in groups, so that
// stopping halfway loses little. The address is a parameter so that a test can
// use its own server.
func FetchMessages(client *http.Client, address string, ids []string, save func([]Message) error) error {
	done := 0
	for batch := range slices.Chunk(ids, emailsPerMinute) {
		if done > 0 {
			fmt.Fprintf(os.Stderr, "%d of %d emails read. Waiting a minute, because Google limits how fast we can read.\n", done, len(ids))
			time.Sleep(time.Minute)
		}
		messages, err := fetchBatch(client, address, batch)
		if err != nil {
			return err
		}
		if err := save(messages); err != nil {
			return err
		}
		done += len(batch)
	}
	return nil
}

func fetchBatch(client *http.Client, address string, ids []string) ([]Message, error) {
	var (
		wait     sync.WaitGroup
		slots    = make(chan struct{}, 10) // at most 10 downloads at once
		messages = make([]Message, len(ids))
		errs     = make([]error, len(ids))
	)
	for i, id := range ids {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			messages[i], errs[i] = fetchMessage(client, address, id)
		})
	}
	wait.Wait()
	var found []Message
	for i, err := range errs {
		var refused *refusal
		if errors.As(err, &refused) && refused.status == http.StatusNotFound {
			continue // you deleted it after we asked for the list
		}
		if err != nil {
			return nil, err // one is enough: they mostly fail for the same reason
		}
		found = append(found, messages[i])
	}
	return found, nil
}

// ListIDs returns the ids of all messages that match a Gmail search. This is
// cheap: Google gives 500 at a time.
func ListIDs(client *http.Client, address, search string) ([]string, error) {
	var ids []string
	next := ""
	for {
		query := url.Values{"q": {search}, "maxResults": {"500"}}
		if next != "" {
			query.Set("pageToken", next)
		}
		var page struct {
			Messages []struct{ ID string }
			Next     string `json:"nextPageToken"`
		}
		if err := getJSON(client, address+"/messages?"+query.Encode(), &page); err != nil {
			return nil, err
		}
		for _, message := range page.Messages {
			ids = append(ids, message.ID)
		}
		if page.Next == "" {
			return ids, nil
		}
		next = page.Next
	}
}

// refusal is an answer from Gmail that is not 200 OK, with Google's reason.
type refusal struct {
	status  int
	reason  string
	message string
}

func (r *refusal) Error() string {
	return fmt.Sprintf("Gmail answered %d %s: %s", r.status, r.reason, r.message)
}

// tooFast is true when the same question works later. Google uses 403 for this
// too, and also for real refusals, so the status alone is not enough.
func (r *refusal) tooFast() bool {
	return r.status == http.StatusTooManyRequests || r.reason == "rateLimitExceeded" || r.reason == "userRateLimitExceeded"
}

// getJSON asks Gmail, and asks again later when we went too fast. The waits
// together are longer than the minute that the limit counts over.
func getJSON(client *http.Client, address string, into any) error {
	const tries, pause = 4, 30 * time.Second
	for try := 1; ; try++ {
		err := askOnce(client, address, into)
		var refused *refusal
		if !errors.As(err, &refused) || !refused.tooFast() || try == tries {
			return err
		}
		time.Sleep(pause)
	}
}

func askOnce(client *http.Client, address string, into any) error {
	response, err := client.Get(address)
	if err != nil {
		return err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return readRefusal(response)
	}
	return json.NewDecoder(response.Body).Decode(into)
}

func readRefusal(response *http.Response) error {
	var body struct {
		Error struct {
			Message string
			Errors  []struct{ Reason string }
		}
	}
	refused := &refusal{status: response.StatusCode, message: "no reason given"}
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		return refused // not JSON, so the status is all we know
	}
	refused.message = body.Error.Message
	if len(body.Error.Errors) > 0 {
		refused.reason = body.Error.Errors[0].Reason
	}
	return refused
}

// part is a piece of an email. An email with a text and an HTML version has
// both as smaller parts inside it.
type part struct {
	Type    string `json:"mimeType"`
	Headers []struct{ Name, Value string }
	Body    struct{ Data string }
	Parts   []part
}

func (p part) header(name string) string {
	for _, header := range p.Headers {
		if strings.EqualFold(header.Name, name) {
			return header.Value
		}
	}
	return ""
}

// find returns the first text of the given type, looking inside parts too.
func (p part) find(contentType string) string {
	if p.Type == contentType && p.Body.Data != "" {
		content, err := base64.RawURLEncoding.DecodeString(strings.TrimRight(p.Body.Data, "="))
		if err == nil {
			return string(content)
		}
	}
	for _, inner := range p.Parts {
		if text := inner.find(contentType); text != "" {
			return text
		}
	}
	return ""
}

func fetchMessage(client *http.Client, address, id string) (Message, error) {
	var raw json.RawMessage
	if err := getJSON(client, address+"/messages/"+url.PathEscape(id)+"?format=full", &raw); err != nil {
		return Message{}, err
	}
	var content struct {
		ThreadID string
		Payload  part
		Date     string `json:"internalDate"` // milliseconds since 1970, as text
	}
	if err := json.Unmarshal(raw, &content); err != nil {
		return Message{}, fmt.Errorf("email %s: %w", id, err)
	}
	millis, err := strconv.ParseInt(content.Date, 10, 64)
	if err != nil {
		return Message{}, fmt.Errorf("date of email %s: %w", id, err)
	}
	email := Email{
		ID:      id,
		Subject: content.Payload.header("Subject"),
		Date:    time.UnixMilli(millis),
		Body:    readBody(content.Payload),
	}
	if from, err := mail.ParseAddress(content.Payload.header("From")); err == nil {
		email.FromName, email.FromAddress = from.Name, from.Address
	}
	return Message{ThreadID: content.ThreadID, Email: email, Raw: raw}, nil
}

// readBody prefers the HTML version: some senders put only "open this in a
// browser" in the text version.
func readBody(payload part) string {
	if html := payload.find("text/html"); html != "" {
		if text, err := textOf(strings.NewReader(html)); err == nil && text != "" {
			return text
		}
	}
	return strings.Join(strings.Fields(payload.find("text/plain")), " ")
}

func textOf(html io.Reader) (string, error) {
	doc, err := goquery.NewDocumentFromReader(html)
	if err != nil {
		return "", err
	}
	doc.Find("style, script, title").Remove()
	// Without this, "<p>Hello</p><p>Thanks" would become "HelloThanks".
	doc.Find("p, div, br, td, li, h1, h2, h3").AfterHtml(" ")
	return strings.Join(strings.Fields(doc.Text()), " "), nil
}
