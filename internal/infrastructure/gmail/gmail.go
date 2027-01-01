package gmail

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	netmail "net/mail"
	"net/url"
	"slices"
	"strconv"
	"strings"
	"sync"
	"time"

	"github.com/PuerkitoBio/goquery"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

const URL = "https://gmail.googleapis.com/gmail/v1/users/me"

// Google allows 6,000 units a minute for each user, and one full email costs 60.
// That is 100 emails a minute, so stay a little below it.
const emailsPerMinute = 90

func fetchMessages(ctx context.Context, client *http.Client, address string, ids []string, save func([]mail.Message) error) error {
	done := 0
	for batch := range slices.Chunk(ids, emailsPerMinute) {
		if done > 0 {
			if err := sleep(ctx, time.Minute); err != nil {
				return err
			}
		}
		messages, err := fetchBatch(ctx, client, address, batch)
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

func sleep(ctx context.Context, pause time.Duration) error {
	select {
	case <-time.After(pause):
		return nil
	case <-ctx.Done():
		return ctx.Err()
	}
}

func fetchBatch(ctx context.Context, client *http.Client, address string, ids []string) ([]mail.Message, error) {
	var (
		wait     sync.WaitGroup
		slots    = make(chan struct{}, 10)
		messages = make([]mail.Message, len(ids))
		errs     = make([]error, len(ids))
	)
	for i, id := range ids {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			messages[i], errs[i] = fetchMessage(ctx, client, address, id)
		})
	}
	wait.Wait()
	var found []mail.Message
	for i, err := range errs {
		var refused *refusal
		if errors.As(err, &refused) && refused.status == http.StatusNotFound {
			continue
		}
		if err != nil {
			return nil, err
		}
		found = append(found, messages[i])
	}
	return found, nil
}

func listIDs(ctx context.Context, client *http.Client, address, search string) ([]string, error) {
	var ids []string
	next := ""
	for {
		// Gmail leaves out the trash unless you ask for both. The search itself leaves out the spam.
		query := url.Values{"q": {search}, "maxResults": {"500"}, "includeSpamTrash": {"true"}}
		if next != "" {
			query.Set("pageToken", next)
		}
		var page struct {
			Messages []struct{ ID string }
			Next     string `json:"nextPageToken"`
		}
		if err := getJSON(ctx, client, address+"/messages?"+query.Encode(), &page); err != nil {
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

type refusal struct {
	status  int
	reason  string
	message string
}

func (r *refusal) Error() string {
	return fmt.Sprintf("Gmail answered %d %s: %s", r.status, r.reason, r.message)
}

// Google uses 403 for going too fast and also for real refusals, so the status
// alone is not enough.
func (r *refusal) tooFast() bool {
	return r.status == http.StatusTooManyRequests || r.reason == "rateLimitExceeded" || r.reason == "userRateLimitExceeded"
}

func getJSON(ctx context.Context, client *http.Client, address string, into any) error {
	const tries, pause = 4, 30 * time.Second
	for try := 1; ; try++ {
		err := askOnce(client, address, into)
		var refused *refusal
		if !errors.As(err, &refused) || !refused.tooFast() || try == tries {
			return err
		}
		if err := sleep(ctx, pause); err != nil {
			return err
		}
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
		return refused
	}
	refused.message = body.Error.Message
	if len(body.Error.Errors) > 0 {
		refused.reason = body.Error.Errors[0].Reason
	}
	return refused
}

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

func fetchMessage(ctx context.Context, client *http.Client, address, id string) (mail.Message, error) {
	var raw json.RawMessage
	if err := getJSON(ctx, client, address+"/messages/"+url.PathEscape(id)+"?format=full", &raw); err != nil {
		return mail.Message{}, err
	}
	var content struct {
		ThreadID string
		Payload  part
		Date     string `json:"internalDate"`
	}
	if err := json.Unmarshal(raw, &content); err != nil {
		return mail.Message{}, fmt.Errorf("email %s: %w", id, err)
	}
	millis, err := strconv.ParseInt(content.Date, 10, 64)
	if err != nil {
		return mail.Message{}, fmt.Errorf("date of email %s: %w", id, err)
	}
	email := mail.Email{
		ID:      id,
		Subject: content.Payload.header("Subject"),
		Date:    time.UnixMilli(millis),
		Body:    readBody(content.Payload),
	}
	if from, err := netmail.ParseAddress(content.Payload.header("From")); err == nil {
		email.FromName, email.FromAddress = from.Name, from.Address
	}
	return mail.Message{ThreadID: content.ThreadID, Email: email, Raw: raw}, nil
}

// Some senders put only "open this in a browser" in the text version.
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
	doc.Find("p, div, br, td, li, h1, h2, h3").AfterHtml(" ")
	return strings.Join(strings.Fields(doc.Text()), " "), nil
}
