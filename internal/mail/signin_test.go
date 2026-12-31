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

type signInTest struct {
	token   string
	google  fakeweb.Func
	browser func(t *testing.T, link string)
}

func (st signInTest) run(t *testing.T) (client *http.Client, saved string, err error) {
	t.Helper()
	folder := t.TempDir()
	credentials, token := filepath.Join(folder, "credentials.json"), filepath.Join(folder, "token.json")
	writeFile(t, credentials, desktopApp)
	if st.token != "" {
		writeFile(t, token, st.token)
	}
	google := fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host == "gmail.example" {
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
	ctx, stop := context.WithCancel(context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Transport: google}))
	defer stop()
	client, err = signIn(ctx, credentials, token, func(link string) {
		if st.browser == nil {
			t.Error("asked you to sign in, but that was not needed")
			stop()
			return
		}
		go st.browser(t, link)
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

type firstSignIn struct {
	asked, exchanged url.Values
	client           *http.Client
	saved            string
}

func signInFirst(t *testing.T) firstSignIn {
	t.Helper()
	var result firstSignIn
	var err error
	result.client, result.saved, err = signInTest{
		browser: func(t *testing.T, link string) {
			result.asked = questionIn(t, link)
			agree(t, link)
		},
		google: func(w http.ResponseWriter, r *http.Request) {
			if err := r.ParseForm(); err != nil {
				t.Error(err)
			}
			result.exchanged = r.PostForm
			giveToken(w, r)
		},
	}.run(t)
	if err != nil {
		t.Fatal(err)
	}
	return result
}

func TestSignInOnlyAsksToRead(t *testing.T) {
	if got := signInFirst(t).asked.Get("scope"); got != "https://www.googleapis.com/auth/gmail.readonly" {
		t.Errorf("asked for %q, but the app must only read", got)
	}
}

func TestSignInSendsTheCodeFromTheBrowser(t *testing.T) {
	if got := signInFirst(t).exchanged.Get("code"); got != "the-code" {
		t.Errorf("sent the code %q", got)
	}
}

func TestSignInProvesThatItAskedTheQuestion(t *testing.T) {
	result := signInFirst(t)
	if oauth2.S256ChallengeFromVerifier(result.exchanged.Get("code_verifier")) != result.asked.Get("code_challenge") {
		t.Error("the verifier does not fit the question")
	}
}

func TestSignInUsesTheNewToken(t *testing.T) {
	if got := tokenOf(t, signInFirst(t).client); got != "Bearer new" {
		t.Errorf("the client uses %q", got)
	}
}

func TestSignInSavesTheToken(t *testing.T) {
	saved := signInFirst(t).saved
	if !strings.Contains(saved, `"access_token":"new"`) || !strings.Contains(saved, `"refresh_token":"refresh"`) {
		t.Error("the token was not saved, so you would have to sign in every time")
	}
}

func TestSignInIgnoresAnAnswerToAnotherQuestion(t *testing.T) {
	_, _, err := signInTest{google: giveToken, browser: func(t *testing.T, link string) {
		visit(t, link, url.Values{"state": {"wrong"}, "code": {"stolen"}}, http.StatusBadRequest)
		agree(t, link)
	}}.run(t)
	if err != nil {
		t.Errorf("the right answer came after it, but got %v", err)
	}
}

func refuseOldToken(w http.ResponseWriter, r *http.Request) {
	if r.FormValue("grant_type") == "refresh_token" {
		w.WriteHeader(http.StatusBadRequest)
		fmt.Fprint(w, `{"error": "invalid_grant"}`)
		return
	}
	giveToken(w, r)
}

var laterSignIns = []struct {
	name  string
	test  signInTest
	token string
}{
	{"still valid", signInTest{token: validToken}, "saved"},
	{"too old, so get a fresh one", signInTest{token: oldToken, google: giveToken}, "new"},
	{"ended by Google, so ask you again", signInTest{token: oldToken, google: refuseOldToken, browser: agree}, "new"},
}

func TestLaterSignInUsesTheRightToken(t *testing.T) {
	for _, tt := range laterSignIns {
		t.Run(tt.name, func(t *testing.T) {
			client, _, err := tt.test.run(t)
			if err != nil {
				t.Fatal(err)
			}
			if got := tokenOf(t, client); got != "Bearer "+tt.token {
				t.Errorf("the client uses %q, want %q", got, tt.token)
			}
		})
	}
}

func TestLaterSignInSavesTheToken(t *testing.T) {
	for _, tt := range laterSignIns {
		t.Run(tt.name, func(t *testing.T) {
			if _, saved, err := tt.test.run(t); err != nil || !strings.Contains(saved, `"access_token":"`+tt.token+`"`) {
				t.Errorf("the token %q was not saved, error %v", tt.token, err)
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

func savedClient(t *testing.T, token string, google fakeweb.Func) (*http.Client, error) {
	t.Helper()
	folder := t.TempDir()
	credentials, tokenPath := filepath.Join(folder, "credentials.json"), filepath.Join(folder, "token.json")
	writeFile(t, credentials, desktopApp)
	writeFile(t, tokenPath, token)
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host == "gmail.example" {
			fmt.Fprint(w, r.Header.Get("Authorization"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		google(w, r)
	})})
	return SavedClient(ctx, credentials, tokenPath)
}

func TestSavedClientRenewsAnOldToken(t *testing.T) {
	client, err := savedClient(t, oldToken, giveToken)
	if err != nil {
		t.Fatal(err)
	}
	if got := tokenOf(t, client); got != "Bearer new" {
		t.Errorf("the client uses %q", got)
	}
}

func TestSavedClientSaysThatTheSignInHasEnded(t *testing.T) {
	if _, err := savedClient(t, oldToken, refuseOldToken); !errors.Is(err, ErrSignInEnded) {
		t.Errorf("got %v", err)
	}
}

func TestSavedClientDoesNotBlameTheSignInWhenGoogleIsDown(t *testing.T) {
	_, err := savedClient(t, oldToken, func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(http.StatusServiceUnavailable) })
	if err == nil || errors.Is(err, ErrSignInEnded) {
		t.Errorf("got %v", err)
	}
}

func TestSavedClientRefusesABrokenToken(t *testing.T) {
	if _, err := savedClient(t, "not json", giveToken); err == nil {
		t.Error("want an error")
	}
}
