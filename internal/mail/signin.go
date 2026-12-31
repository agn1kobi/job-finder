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

func SignIn(ctx context.Context, credentialsPath, tokenPath string) (*http.Client, error) {
	return signIn(ctx, credentialsPath, tokenPath, func(link string) {
		fmt.Printf("Open this link to let the app read your Gmail:\n\n%s\n\n", link)
	})
}

func signIn(ctx context.Context, credentialsPath, tokenPath string, showLink func(string)) (*http.Client, error) {
	config, err := readCredentials(credentialsPath)
	if err != nil {
		return nil, err
	}
	if token, err := readToken(tokenPath); err == nil {
		fresh, err := config.TokenSource(ctx, token).Token()
		if err == nil {
			return config.Client(ctx, fresh), saveToken(tokenPath, fresh)
		}
		if !hasEnded(err) {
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

// Only this refusal means "sign in again". Being offline does not, and neither
// does a problem at Google.
func hasEnded(err error) bool {
	var refused *oauth2.RetrieveError
	return errors.As(err, &refused) && refused.ErrorCode == "invalid_grant"
}

var ErrSignInEnded = errors.New("the Gmail sign-in has ended, so sign in again")

// NewClient uses an earlier sign-in, for a server where nobody can answer a question.
func NewClient(ctx context.Context, credentials, savedToken []byte) (*http.Client, error) {
	config, err := parseCredentials(credentials)
	if err != nil {
		return nil, err
	}
	token := new(oauth2.Token)
	if err := json.Unmarshal(savedToken, token); err != nil {
		return nil, fmt.Errorf("the saved Gmail sign-in: %w", err)
	}
	fresh, err := config.TokenSource(ctx, token).Token()
	if hasEnded(err) {
		return nil, ErrSignInEnded
	}
	if err != nil {
		return nil, err
	}
	return config.Client(ctx, fresh), nil
}

func readCredentials(path string) (*oauth2.Config, error) {
	content, err := os.ReadFile(path)
	if err != nil {
		return nil, fmt.Errorf("%w (the README explains how to get this file)", err)
	}
	config, err := parseCredentials(content)
	if err != nil {
		return nil, fmt.Errorf("%s: %w", path, err)
	}
	return config, nil
}

func parseCredentials(content []byte) (*oauth2.Config, error) {
	var file struct {
		Installed struct {
			ID     string `json:"client_id"`
			Secret string `json:"client_secret"`
		}
	}
	if err := json.Unmarshal(content, &file); err != nil {
		return nil, err
	}
	if file.Installed.ID == "" {
		return nil, errors.New("this is not for a desktop app")
	}
	return &oauth2.Config{
		ClientID:     file.Installed.ID,
		ClientSecret: file.Installed.Secret,
		Endpoint:     endpoints.Google,
		Scopes:       []string{"https://www.googleapis.com/auth/gmail.readonly"},
	}, nil
}

func askForToken(ctx context.Context, config *oauth2.Config, showLink func(string)) (*oauth2.Token, error) {
	listener, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		return nil, err
	}
	config.RedirectURL = "http://" + listener.Addr().String()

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
		default:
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
	return os.WriteFile(path, content, 0o600)
}
