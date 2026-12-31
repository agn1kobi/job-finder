package mail

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"golang.org/x/oauth2"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

const (
	desktopApp = `{"installed": {"client_id": "example-app", "client_secret": "example"}}`
	validToken = `{"access_token": "saved", "refresh_token": "refresh", "expiry": "2999-01-01T00:00:00Z"}`
	oldToken   = `{"access_token": "saved", "refresh_token": "refresh", "expiry": "2020-01-01T00:00:00Z"}`
)

// signInTest is one sign-in: the files on this computer, and how Google and
// you behave.
type signInTest struct {
	token   string                          // the saved one, empty for none
	google  fakeweb.Func                    // answers when the app asks for a token
	browser func(t *testing.T, link string) // what you do with the link, nil when there should be none
}

// run signs in, and returns the client and what is in the token file after.
func (st signInTest) run(t *testing.T) (client *http.Client, saved string, err error) {
	t.Helper()
	folder := t.TempDir()
	credentials, token := filepath.Join(folder, "credentials.json"), filepath.Join(folder, "token.json")
	writeFile(t, credentials, desktopApp)
	if st.token != "" {
		writeFile(t, token, st.token)
	}
	google := fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host == "gmail.example" { // show which token the client uses
			fmt.Fprint(w, r.Header.Get("Authorization"))
			return
		}
		if st.google == nil {
			t.Errorf("unexpected request to %s", r.URL)
			return
		}
		w.Header().Set("Content-Type", "application/json")
		st.google(w, r)
	})
	// The oauth2 package takes its web client from the context.
	ctx, stop := context.WithCancel(context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Transport: google}))
	defer stop()
	client, err = signIn(ctx, credentials, token, func(link string) {
		if st.browser == nil {
			t.Error("asked you to sign in, but that was not needed")
			stop() // or it waits minutes for you
			return
		}
		go st.browser(t, link) // the app answers the browser only after this returns
	})
	content, readErr := os.ReadFile(token)
	if readErr != nil && !errors.Is(readErr, os.ErrNotExist) {
		t.Fatal(readErr)
	}
	return client, string(content), err
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func giveToken(w http.ResponseWriter, _ *http.Request) {
	fmt.Fprint(w, `{"access_token": "new", "refresh_token": "refresh", "token_type": "Bearer", "expires_in": 3600}`)
}

// agree clicks Continue on Google's page, which sends the browser back.
func agree(t *testing.T, link string) {
	answer := url.Values{"state": {questionIn(t, link).Get("state")}, "code": {"the-code"}}
	visit(t, link, answer, http.StatusOK)
}

func questionIn(t *testing.T, link string) url.Values {
	address, err := url.Parse(link)
	if err != nil {
		t.Error(err)
		return nil
	}
	return address.Query()
}

// visit opens the address that Google sends the browser back to.
func visit(t *testing.T, link string, answer url.Values, want int) {
	response, err := http.Get(questionIn(t, link).Get("redirect_uri") + "/?" + answer.Encode())
	if err != nil {
		t.Error(err)
		return
	}
	defer response.Body.Close()
	if response.StatusCode != want {
		t.Errorf("the browser got %d, want %d", response.StatusCode, want)
	}
}

func tokenOf(t *testing.T, client *http.Client) string {
	t.Helper()
	response, err := client.Get("https://gmail.example/")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	content, err := io.ReadAll(response.Body)
	if err != nil {
		t.Fatal(err)
	}
	return string(content)
}

func TestFirstSignIn(t *testing.T) {
	var asked url.Values
	client, saved, err := signInTest{
		browser: func(t *testing.T, link string) {
			asked = questionIn(t, link)
			// Another website can guess the address, but not the state.
			visit(t, link, url.Values{"state": {"wrong"}, "code": {"stolen"}}, http.StatusBadRequest)
			agree(t, link)
		},
		google: func(w http.ResponseWriter, r *http.Request) {
			if r.FormValue("code") != "the-code" {
				t.Errorf("code = %q", r.FormValue("code"))
			}
			if oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != asked.Get("code_challenge") {
				t.Error("the verifier does not fit the question")
			}
			giveToken(w, r)
		},
	}.run(t)
	if err != nil {
		t.Fatal(err)
	}
	if got := asked.Get("scope"); got != "https://www.googleapis.com/auth/gmail.readonly" {
		t.Errorf("asked for %q, but the app must only read", got)
	}
	if got := tokenOf(t, client); got != "Bearer new" {
		t.Errorf("the client uses %q", got)
	}
	if !strings.Contains(saved, `"access_token":"new"`) || !strings.Contains(saved, `"refresh_token":"refresh"`) {
		t.Error("the token was not saved, so you would have to sign in every time")
	}
}

func TestSavedSignIn(t *testing.T) {
	refuse := func(w http.ResponseWriter, r *http.Request) {
		if r.FormValue("grant_type") == "refresh_token" {
			w.WriteHeader(http.StatusBadRequest)
			fmt.Fprint(w, `{"error": "invalid_grant"}`)
			return
		}
		giveToken(w, r)
	}
	tests := []struct {
		name string
		test signInTest
		want string
	}{
		{"still valid", signInTest{token: validToken}, "Bearer saved"},
		{"too old, so get a fresh one", signInTest{token: oldToken, google: giveToken}, "Bearer new"},
		{"ended by Google, so ask you again", signInTest{token: oldToken, google: refuse, browser: agree}, "Bearer new"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			client, saved, err := tt.test.run(t)
			if err != nil {
				t.Fatal(err)
			}
			if got := tokenOf(t, client); got != tt.want {
				t.Errorf("the client uses %q, want %q", got, tt.want)
			}
			if name := strings.TrimPrefix(tt.want, "Bearer "); !strings.Contains(saved, name) {
				t.Errorf("the token %q was not saved", name)
			}
		})
	}
}

func TestSignInFails(t *testing.T) {
	t.Run("you say no", func(t *testing.T) {
		_, saved, err := signInTest{browser: func(t *testing.T, link string) {
			answer := url.Values{"state": {questionIn(t, link).Get("state")}, "error": {"access_denied"}}
			visit(t, link, answer, http.StatusOK)
		}}.run(t)
		if err == nil || !strings.Contains(err.Error(), "access_denied") || saved != "" {
			t.Errorf("got %v, and saved %d bytes", err, len(saved))
		}
	})
	// That says nothing about the sign-in, so keep it.
	t.Run("Google is down", func(t *testing.T) {
		_, saved, err := signInTest{token: oldToken, google: func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusServiceUnavailable)
		}}.run(t)
		if err == nil || saved != oldToken {
			t.Errorf("got %v, and the saved token must stay", err)
		}
	})
}

func TestTokenIsOnlyForYou(t *testing.T) {
	path := filepath.Join(t.TempDir(), "token.json")
	if err := saveToken(path, &oauth2.Token{AccessToken: "example", Expiry: time.Now()}); err != nil {
		t.Fatal(err)
	}
	info, err := os.Stat(path)
	if err != nil || info.Mode().Perm() != 0o600 {
		t.Errorf("got %v and %v, want a file that only you can read", info.Mode(), err)
	}
}

func TestWrongCredentials(t *testing.T) {
	path := filepath.Join(t.TempDir(), "credentials.json")
	if _, err := readCredentials(path); err == nil || !strings.Contains(err.Error(), "README") {
		t.Errorf("no file: got %v, want a hint where to get it", err)
	}
	for content, want := range map[string]string{
		`{"web": {"client_id": "x"}}`: "not for a desktop app",
		`not json`:                    "credentials.json",
	} {
		writeFile(t, path, content)
		if _, err := readCredentials(path); err == nil || !strings.Contains(err.Error(), want) {
			t.Errorf("%s: got %v, want %q", content, err, want)
		}
	}
}
