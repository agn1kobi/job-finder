package login

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"
)

const (
	callbackPath = "/login/callback"
	whoAmI       = "https://openidconnect.googleapis.com/v1/userinfo"

	// Browsers only accept the __Host- prefix from this exact site over https.
	sessionCookie = "__Host-session"
	attemptCookie = "__Host-login"

	sessionTime = 30 * 24 * time.Hour
	attemptTime = 10 * time.Minute
)

type Guard struct {
	config Config
	oauth  *oauth2.Config
	client *http.Client
	now    func() time.Time
}

func New(config Config, client *http.Client) *Guard {
	return &Guard{config: config, client: client, now: time.Now, oauth: &oauth2.Config{
		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		Endpoint:     endpoints.Google,
		RedirectURL:  config.PublicURL + callbackPath,
		Scopes:       []string{"openid", "email"},
	}}
}

func (g *Guard) Protect(next http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", g.start)
	mux.HandleFunc("GET "+callbackPath, g.finish)
	mux.HandleFunc("POST /logout", g.logout)
	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if !g.signedIn(r) {
			askToSignIn(w, http.StatusUnauthorized, "")
			return
		}
		next.ServeHTTP(w, r)
	})
	return mux
}

func (g *Guard) signedIn(r *http.Request) bool {
	values, ok := g.read(r, sessionCookie)
	return ok && len(values) == 1 && g.isOwner(values[0])
}

func (g *Guard) isOwner(email string) bool {
	return strings.EqualFold(email, g.config.Email)
}

func (g *Guard) start(w http.ResponseWriter, r *http.Request) {
	state, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	if err := g.write(w, attemptCookie, attemptTime, state, verifier); err != nil {
		http.Error(w, "The sign-in could not start.", http.StatusInternalServerError)
		return
	}
	address := g.oauth.AuthCodeURL(state, oauth2.S256ChallengeOption(verifier), oauth2.SetAuthURLParam("prompt", "select_account"))
	http.Redirect(w, r, address, http.StatusSeeOther)
}

func (g *Guard) finish(w http.ResponseWriter, r *http.Request) {
	attempt, ok := g.read(r, attemptCookie)
	forget(w, attemptCookie)
	if !ok || len(attempt) != 2 || r.FormValue("state") != attempt[0] {
		askToSignIn(w, http.StatusBadRequest, "That sign-in was too old or not started here. Try again.")
		return
	}
	email, err := g.ask(r.Context(), r.FormValue("code"), attempt[1])
	if err != nil {
		slog.Error("sign-in failed", "error", err)
		askToSignIn(w, http.StatusBadGateway, "Google did not confirm who you are. Try again.")
		return
	}
	if !g.isOwner(email) {
		slog.Warn("sign-in refused: another address")
		askToSignIn(w, http.StatusForbidden, "This app belongs to somebody else.")
		return
	}
	if err := g.write(w, sessionCookie, sessionTime, email); err != nil {
		http.Error(w, "The sign-in could not be saved.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (g *Guard) ask(ctx context.Context, code, verifier string) (string, error) {
	if code == "" {
		return "", errors.New("google sent no code")
	}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, g.client)
	token, err := g.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier))
	if err != nil {
		return "", err
	}
	response, err := g.oauth.Client(ctx, token).Get(whoAmI)
	if err != nil {
		return "", err
	}
	defer response.Body.Close()
	if response.StatusCode != http.StatusOK {
		return "", fmt.Errorf("google answered %s", response.Status)
	}
	var person struct {
		Email    string `json:"email"`
		Verified bool   `json:"email_verified"`
	}
	if err := json.NewDecoder(io.LimitReader(response.Body, 1<<20)).Decode(&person); err != nil {
		return "", err
	}
	if !person.Verified {
		return "", errors.New("google did not verify this address")
	}
	return person.Email, nil
}

func (g *Guard) logout(w http.ResponseWriter, _ *http.Request) {
	forget(w, sessionCookie)
	askToSignIn(w, http.StatusOK, "You are signed out.")
}

func (g *Guard) read(r *http.Request, name string) ([]string, bool) {
	cookie, err := r.Cookie(name)
	if err != nil {
		return nil, false
	}
	return open(g.config.Key, name, cookie.Value, g.now())
}

func (g *Guard) write(w http.ResponseWriter, name string, lasts time.Duration, values ...string) error {
	value, err := seal(g.config.Key, sealed{Purpose: name, Expires: g.now().Add(lasts), Values: values})
	if err != nil {
		return err
	}
	http.SetCookie(w, cookie(name, value, int(lasts.Seconds())))
	return nil
}

func forget(w http.ResponseWriter, name string) {
	http.SetCookie(w, cookie(name, "", -1))
}

func cookie(name, value string, seconds int) *http.Cookie {
	return &http.Cookie{Name: name, Value: value, Path: "/", MaxAge: seconds, Secure: true, HttpOnly: true, SameSite: http.SameSiteLaxMode}
}

func askToSignIn(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Sign in</title></head>
<body><p>%s</p><p><a href="/login">Sign in with Google</a></p></body>
</html>
`, message)
}
