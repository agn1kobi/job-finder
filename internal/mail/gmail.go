package mail

import (
	"context"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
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
	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

// GmailURL is the address of the Gmail API, for FetchEmails.
const GmailURL = "https://gmail.googleapis.com/gmail/v1/users/me"

// Email is one message, with only the parts we need.
type Email struct {
	FromName    string
	FromAddress string
	Subject     string
	Body        string
	Date        time.Time
}

// SignIn returns a client that may read Gmail. The first time, and again when
// Google has ended the sign-in, it asks you to open a link in your browser.
// The credentials come from Google Cloud, see the README. The token is written
// after you sign in.
func SignIn(ctx context.Context, credentialsPath, tokenPath string) (*http.Client, error) {
	config, err := readCredentials(credentialsPath)
	if err != nil {
		return nil, err
	}
	if token, err := readToken(tokenPath); err == nil {
		// Token asks Google for a fresh one when the saved one is too old.
		fresh, err := config.TokenSource(ctx, token).Token()
		if err == nil {
			return config.Client(ctx, fresh), saveToken(tokenPath, fresh)
		}
		// Only a refusal by Google means "sign in again". Being offline does not.
		var refused *oauth2.RetrieveError
		if !errors.As(err, &refused) {
			return nil, err
		}
		fmt.Println("Your Gmail sign-in has ended.")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	token, err := askForToken(ctx, config)
	if err != nil {
		return nil, err
	}
	return config.Client(ctx, token), saveToken(tokenPath, token)
}

func readCredentials(path string) (*oauth2.Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w (the README explains how to get this file)", err)
	}
	var file struct {
		Installed struct {
			ID     string `json:"client_id"`
			Secret string `json:"client_secret"`
		}
	}
	if err := json.Unmarshal(content, &file); err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	if file.Installed.ID == "" {
		return nil, fmt.Errorf("%s is not for a desktop app", path)
	}
	return &oauth2.Config{
		ClientID:     file.Installed.ID,
		ClientSecret: file.Installed.Secret,
		Endpoint:     endpoints.Google,
		// Read only: with this permission the app cannot send or delete mail.
		Scopes: []string{"https://www.googleapis.com/auth/gmail.readonly"},
	}, nil
}

// askForToken starts a tiny web server on this computer. After you agree,
// Google sends your browser back to it with a code that we swap for a token.
func askForToken(ctx context.Context, config *oauth2.Config) (*oauth2.Token, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0") // 0: any free port
	if err != nil {
		return nil, err
	}
	config.RedirectURL = "http://" + listener.Addr().String()

	// state proves that the answer belongs to our question, and verifier
	// proves to Google that the one with the code is also the one who asked.
	state, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	fmt.Printf("Open this link to let the app read your Gmail:\n\n%s\n\n",
		config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier)))

	type answer struct {
		code string
		err  error
	}
	answers := make(chan answer, 1)
	server := &http.Server{ReadHeaderTimeout: 10 * time.Second, Handler: http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query()
		if query.Get("state") != state {
			http.Error(w, "This is not the sign-in I asked for.", http.StatusBadRequest)
			return
		}
		result := answer{code: query.Get("code")}
		if result.code == "" {
			result.err = fmt.Errorf("sign-in refused by Google: %s", query.Get("error"))
		}
		fmt.Fprintln(w, "Done. You can close this tab and go back to the terminal.")
		select {
		case answers <- result:
		default: // the browser asked twice
		}
	})}
	go server.Serve(listener)
	defer server.Shutdown(ctx)

	select {
	case result := <-answers:
		if result.err != nil {
			return nil, result.err
		}
		return config.Exchange(ctx, result.code, oauth2.VerifierOption(verifier))
	case <-time.After(5 * time.Minute):
		return nil, errors.New("nobody signed in within 5 minutes")
	}
}

func readToken(path string) (*oauth2.Token, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	token := new(oauth2.Token)
	return token, json.Unmarshal(content, token)
}

func saveToken(path string, token *oauth2.Token) error {
	content, err := json.Marshal(token) //nolint:gosec // saving the token is the point
	if err != nil {
		return err
	}
	return os.WriteFile(path, content, 0o600) // only you can read it
}

// Google allows 6,000 units a minute for each user, and one full email costs
// 60. That is 100 emails a minute, so stay a little below it.
const emailsPerMinute = 90

// FetchEmails reads every message that matches a Gmail search. The address is
// a parameter so that a test can use its own server.
func FetchEmails(client *http.Client, address, search string) ([]Email, error) {
	ids, err := searchEmails(client, address, search)
	if err != nil {
		return nil, err
	}
	var emails []Email
	for batch := range slices.Chunk(ids, emailsPerMinute) {
		if len(emails) > 0 {
			fmt.Fprintf(os.Stderr, "%d of %d emails read. Waiting a minute, because Google limits how fast we can read.\n", len(emails), len(ids))
			time.Sleep(time.Minute)
		}
		read, err := fetchBatch(client, address, batch)
		if err != nil {
			return nil, err
		}
		emails = append(emails, read...)
	}
	return emails, nil
}

func fetchBatch(client *http.Client, address string, ids []string) ([]Email, error) {
	var (
		wait   sync.WaitGroup
		slots  = make(chan struct{}, 10) // at most 10 downloads at once
		emails = make([]Email, len(ids))
		errs   = make([]error, len(ids))
	)
	for i, id := range ids {
		wait.Go(func() {
			slots <- struct{}{}
			defer func() { <-slots }()
			emails[i], errs[i] = fetchEmail(client, address, id)
		})
	}
	wait.Wait()
	for _, err := range errs {
		if err != nil {
			return nil, err // one is enough: they mostly fail for the same reason
		}
	}
	return emails, nil
}

// searchEmails collects the ids page by page.
func searchEmails(client *http.Client, address, search string) ([]string, error) {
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

func fetchEmail(client *http.Client, address, id string) (Email, error) {
	var message struct {
		Payload part
		Date    string `json:"internalDate"` // milliseconds since 1970, as text
	}
	if err := getJSON(client, address+"/messages/"+url.PathEscape(id)+"?format=full", &message); err != nil {
		return Email{}, err
	}
	millis, err := strconv.ParseInt(message.Date, 10, 64)
	if err != nil {
		return Email{}, fmt.Errorf("date of email %s: %w", id, err)
	}
	email := Email{
		Subject: message.Payload.header("Subject"),
		Date:    time.UnixMilli(millis),
		Body:    readBody(message.Payload),
	}
	if from, err := mail.ParseAddress(message.Payload.header("From")); err == nil {
		email.FromName, email.FromAddress = from.Name, from.Address
	}
	return email, nil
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
