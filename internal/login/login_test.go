package login

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"net/url"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
	"github.com/agn1kobi/job-finder/internal/mail"
)

var testConfig = Config{
	PublicURL: "https://jobs.example", Email: "me@example.com",
	ClientID: "id", ClientSecret: "secret", Key: strings.Repeat("k", shortestKey),
}

type site struct {
	guard   *Guard
	handler http.Handler
	clock   time.Time
	person  string
	cookies map[string]string
	scope   string
	saved   *oauth2.Token
}

func (s *site) Save(_ context.Context, token *oauth2.Token) error {
	s.saved = token
	return nil
}

func newSite(person string) *site {
	s := &site{person: person, clock: time.Date(2026, 12, 31, 12, 0, 0, 0, time.UTC), cookies: map[string]string{}}
	google := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if r.URL.Host == "openidconnect.googleapis.com" {
			fmt.Fprint(w, s.person)
			return
		}
		if r.FormValue("code") != "good" || r.FormValue("code_verifier") == "" {
			http.Error(w, `{"error": "invalid_grant"}`, http.StatusBadRequest)
			return
		}
		fmt.Fprintf(w, `{"access_token": "token", "refresh_token": "refresh", "token_type": "Bearer", "scope": %q}`, s.scope)
	})}
	s.guard = New(testConfig, google, s)
	s.guard.now = func() time.Time { return s.clock }
	s.handler = s.guard.Protect(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, "private") }))
	return s
}

// send behaves like a browser: it keeps the cookies.
func (s *site) send(method, path string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "https://jobs.example"+path, nil)
	for name, value := range s.cookies {
		request.AddCookie(&http.Cookie{Name: name, Value: value})
	}
	answer := httptest.NewRecorder()
	s.handler.ServeHTTP(answer, request)
	for _, cookie := range answer.Result().Cookies() {
		if cookie.MaxAge < 0 {
			delete(s.cookies, cookie.Name)
		} else {
			s.cookies[cookie.Name] = cookie.Value
		}
	}
	return answer
}

func (s *site) startLogin(t *testing.T) (state string) {
	t.Helper()
	return s.start(t, "/login").Get("state")
}

func (s *site) start(t *testing.T, path string) url.Values {
	t.Helper()
	address, err := url.Parse(s.send(http.MethodGet, path).Header().Get("Location"))
	if err != nil || address.Host != "accounts.google.com" || address.Query().Get("redirect_uri") != "https://jobs.example/login/callback" {
		t.Fatalf("went to %v, %v", address, err)
	}
	return address.Query()
}

func (s *site) isIn() bool {
	return s.send(http.MethodGet, "/").Body.String() == "private"
}

const me = `{"email": "Me@example.com", "email_verified": true}`

func TestOnlyTheOwnerGetsIn(t *testing.T) {
	tests := []struct {
		name   string
		person string
		code   string
		status int
		in     bool
	}{
		{"the owner", me, "good", http.StatusSeeOther, true},
		{"somebody else", `{"email": "you@example.com", "email_verified": true}`, "good", http.StatusForbidden, false},
		{"an address that contains mine", `{"email": "me@example.com.evil.example", "email_verified": true}`, "good", http.StatusForbidden, false},
		{"not verified", `{"email": "me@example.com"}`, "good", http.StatusBadGateway, false},
		{"no address", `{}`, "good", http.StatusBadGateway, false},
		{"a wrong code", me, "bad", http.StatusBadGateway, false},
		{"no code, after a click on cancel", me, "", http.StatusBadGateway, false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			s := newSite(tt.person)
			state := s.startLogin(t)
			if got := s.send(http.MethodGet, "/login/callback?state="+state+"&code="+tt.code).Code; got != tt.status {
				t.Errorf("got %d, want %d", got, tt.status)
			}
			if got := s.isIn(); got != tt.in {
				t.Errorf("in = %v, want %v", got, tt.in)
			}
		})
	}
}

func TestNothingIsOpenWithoutASession(t *testing.T) {
	s := newSite(me)
	for _, path := range []string{"/", "/data", "/health", "/proposals", "/anything", "/login/other", "//"} {
		for _, method := range []string{http.MethodGet, http.MethodPost, http.MethodDelete} {
			if answer := s.send(method, path); strings.Contains(answer.Body.String(), "private") {
				t.Errorf("%s %s is open", method, path)
			}
		}
	}
}

func TestTheSignInMustStartHere(t *testing.T) {
	s := newSite(me)
	state := s.startLogin(t)
	if got := s.send(http.MethodGet, "/login/callback?state=other&code=good").Code; got != http.StatusBadRequest || s.isIn() {
		t.Errorf("another state: got %d", got)
	}
	if got := s.send(http.MethodGet, "/login/callback?state="+state+"&code=good").Code; got != http.StatusBadRequest || s.isIn() {
		t.Errorf("a second try with the same start: got %d", got)
	}
	state = s.startLogin(t)
	s.clock = s.clock.Add(attemptTime)
	if got := s.send(http.MethodGet, "/login/callback?state="+state+"&code=good").Code; got != http.StatusBadRequest || s.isIn() {
		t.Errorf("too late: got %d", got)
	}
}

func signedInSite(t *testing.T) *site {
	t.Helper()
	s := newSite(me)
	s.send(http.MethodGet, "/login/callback?code=good&state="+s.startLogin(t))
	if !s.isIn() {
		t.Fatal("the owner is not in")
	}
	return s
}

func TestASessionEnds(t *testing.T) {
	endings := map[string]func(*site){
		"after its time":         func(s *site) { s.clock = s.clock.Add(sessionTime) },
		"after signing out":      func(s *site) { s.send(http.MethodPost, "/logout") },
		"with another key":       func(s *site) { s.guard.config.Key = strings.Repeat("x", shortestKey) },
		"with another owner":     func(s *site) { s.guard.config.Email = "new@example.com" },
		"when somebody edits it": func(s *site) { s.cookies[sessionCookie] = "x" + s.cookies[sessionCookie] },
		"without its signature":  func(s *site) { s.cookies[sessionCookie], _, _ = strings.Cut(s.cookies[sessionCookie], ".") },
	}
	for name, end := range endings {
		t.Run(name, func(t *testing.T) {
			s := signedInSite(t)
			end(s)
			if s.isIn() {
				t.Error("still in")
			}
		})
	}
}

func TestEveryVisitExtendsTheSession(t *testing.T) {
	s := signedInSite(t)
	for range 3 {
		s.clock = s.clock.Add(sessionTime - time.Hour)
		if !s.isIn() {
			t.Fatal("signed out, although the last visit was recent")
		}
	}
}

func TestAStrangerGetsNoSession(t *testing.T) {
	if cookies := newSite(me).send(http.MethodGet, "/").Result().Cookies(); len(cookies) != 0 {
		t.Errorf("got %v", cookies)
	}
}

func TestAStartedSignInIsNoSession(t *testing.T) {
	s := newSite(me)
	s.startLogin(t)
	s.cookies[sessionCookie] = s.cookies[attemptCookie]
	if s.isIn() {
		t.Error("the cookie of a started sign-in works as a session")
	}
}

func TestCookiesAreSafe(t *testing.T) {
	for _, cookie := range newSite(me).send(http.MethodGet, "/login").Result().Cookies() {
		if !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode || cookie.Path != "/" {
			t.Errorf("got %+v", cookie)
		}
	}
}

func goodSettings() map[string]string {
	return map[string]string{
		"PUBLIC_URL": "https://jobs.example/", "ALLOWED_EMAIL": "me@example.com", "GOOGLE_CLIENT_ID": "id",
		"GOOGLE_CLIENT_SECRET": "secret", "SESSION_KEY": strings.Repeat("k", shortestKey),
	}
}

func readWith(name, value string) error {
	settings := goodSettings()
	settings[name] = value
	_, err := ReadConfig(func(asked string) string { return settings[asked] })
	return err
}

func TestReadConfigAcceptsGoodSettings(t *testing.T) {
	if err := readWith("SESSION_KEY", strings.Repeat("k", shortestKey)); err != nil {
		t.Error(err)
	}
}

func TestReadConfigNamesWhatIsMissing(t *testing.T) {
	for name := range goodSettings() {
		t.Run(name, func(t *testing.T) {
			if err := readWith(name, " "); err == nil || !strings.Contains(err.Error(), name) {
				t.Errorf("got %v", err)
			}
		})
	}
}

func TestReadConfigRefusesAShortKey(t *testing.T) {
	if readWith("SESSION_KEY", strings.Repeat("k", shortestKey-1)) == nil {
		t.Error("a short key can be guessed")
	}
}

func TestReadConfigRefusesAnAddressWithoutHTTPS(t *testing.T) {
	if readWith("PUBLIC_URL", "http://jobs.example") == nil {
		t.Error("without https, others can read the session")
	}
}

func (s *site) connectGmail(t *testing.T) *httptest.ResponseRecorder {
	t.Helper()
	return s.send(http.MethodGet, "/login/callback?code=good&state="+s.start(t, connectPath).Get("state"))
}

func TestConnectGmailKeepsTheKey(t *testing.T) {
	s := signedInSite(t)
	s.scope = "openid " + mail.ReadOnly
	s.connectGmail(t)
	if s.saved == nil || s.saved.RefreshToken != "refresh" {
		t.Errorf("saved %+v", s.saved)
	}
}

func TestConnectGmailOnlyAsksToRead(t *testing.T) {
	if got := signedInSite(t).start(t, connectPath).Get("scope"); got != "openid email "+mail.ReadOnly {
		t.Errorf("asked for %q", got)
	}
}

func TestSignInDoesNotAskForGmail(t *testing.T) {
	if got := newSite(me).start(t, "/login").Get("scope"); got != "openid email" {
		t.Errorf("asked for %q", got)
	}
}

func TestConnectGmailNeedsPermission(t *testing.T) {
	s := signedInSite(t)
	s.scope = "openid"
	if got := s.connectGmail(t).Code; got != http.StatusInternalServerError || s.saved != nil {
		t.Errorf("got %d, and saved %+v", got, s.saved)
	}
}

func TestConnectGmailRefusesAnotherAddress(t *testing.T) {
	s := signedInSite(t)
	s.scope, s.person = mail.ReadOnly, `{"email": "you@example.com", "email_verified": true}`
	if got := s.connectGmail(t).Code; got != http.StatusForbidden || s.saved != nil {
		t.Errorf("got %d, and saved %+v", got, s.saved)
	}
}

func TestAStrangerCannotConnectGmail(t *testing.T) {
	if got := newSite(me).send(http.MethodGet, connectPath).Code; got != http.StatusUnauthorized {
		t.Errorf("got %d", got)
	}
}

func TestEverybodyCanReadThePrivacyPage(t *testing.T) {
	if answer := newSite(me).send(http.MethodGet, "/privacy"); answer.Code != http.StatusOK || !strings.Contains(answer.Body.String(), "<h1>Privacy</h1>") {
		t.Errorf("got %d", answer.Code)
	}
}

func TestTheSignInPageLinksToThePrivacyPage(t *testing.T) {
	if page := newSite(me).send(http.MethodGet, "/").Body.String(); !strings.Contains(page, `href="/privacy"`) {
		t.Errorf("got %s", page)
	}
}
