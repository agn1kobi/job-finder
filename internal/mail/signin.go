package mail

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"os"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

// SignIn returns a client that may read Gmail. The first time, and again when
// Google has ended the sign-in, it asks you to open a link in your browser.
// The credentials come from Google Cloud, see the README. The token is written
// after you sign in.
func SignIn(ctx context.Context, credentialsPath, tokenPath string) (*http.Client, error) {
	return signIn(ctx, credentialsPath, tokenPath, func(link string) {
		fmt.Printf("Open this link to let the app read your Gmail:\n\n%s\n\n", link)
	})
}

// signIn is SignIn with a function that shows you the link, so that a test can
// open it.
func signIn(ctx context.Context, credentialsPath, tokenPath string, showLink func(string)) (*http.Client, error) {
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
		// Only this refusal means "sign in again". Being offline does not, and
		// neither does a problem at Google.
		var refused *oauth2.RetrieveError
		if !errors.As(err, &refused) || refused.ErrorCode != "invalid_grant" {
			return nil, err
		}
		fmt.Println("Your Gmail sign-in has ended.")
	} else if !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	token, err := askForToken(ctx, config, showLink)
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
func askForToken(ctx context.Context, config *oauth2.Config, showLink func(string)) (*oauth2.Token, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0") // 0: any free port
	if err != nil {
		return nil, err
	}
	config.RedirectURL = "http://" + listener.Addr().String()

	// state proves that the answer belongs to our question, and verifier
	// proves to Google that the one with the code is also the one who asked.
	state, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	showLink(config.AuthCodeURL(state, oauth2.AccessTypeOffline, oauth2.S256ChallengeOption(verifier)))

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
	case <-ctx.Done():
		return nil, ctx.Err()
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
