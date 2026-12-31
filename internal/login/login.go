package login

import (
	"context"
	_ "embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"slices"
	"strings"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"

	"github.com/agn1kobi/job-finder/internal/mail"
)

//go:embed privacy.html
var privacyHTML string

const (
	connectPath  = "/gmail/connect"
	callbackPath = "/login/callback"
	whoAmI       = "https://openidconnect.googleapis.com/v1/userinfo"

	// Browsers only accept the __Host- prefix from this exact site over https.
	sessionCookie = "__Host-session"
	attemptCookie = "__Host-login"

	forSession = "session"
	forGmail   = "gmail"

	sessionTime = 30 * 24 * time.Hour
	attemptTime = 10 * time.Minute
)

type GmailKeys interface {
	Save(ctx context.Context, token *oauth2.Token) error
}

type Guard struct {
	config Config
	oauth  *oauth2.Config
	client *http.Client
	keys   GmailKeys
	now    func() time.Time
}

func New(config Config, client *http.Client, keys GmailKeys) *Guard {
	return &Guard{config: config, client: client, keys: keys, now: time.Now, oauth: config.OAuth()}
}

func (config Config) OAuth() *oauth2.Config {
	return &oauth2.Config{
		ClientID:     config.ClientID,
		ClientSecret: config.ClientSecret,
		Endpoint:     endpoints.Google,
		RedirectURL:  config.PublicURL + callbackPath,
		Scopes:       []string{"openid", "email"},
	}
}

func (g *Guard) Protect(next http.Handler) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /login", g.start)
	mux.HandleFunc("GET "+callbackPath, g.finish)
	mux.HandleFunc("POST /logout", g.logout)
	mux.HandleFunc("GET /privacy", showPrivacy)
	mux.Handle("GET "+connectPath, g.onlyOwner(http.HandlerFunc(g.connectGmail)))
	mux.Handle("/", g.onlyOwner(next))
	return mux
}

func (g *Guard) onlyOwner(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !g.signedIn(r) {
			askToSignIn(w, http.StatusUnauthorized, "")
			return
		}
		if err := g.write(w, sessionCookie, sessionTime, g.config.Email); err != nil {
			slog.Error("session not extended", "error", err)
		}
		next.ServeHTTP(w, r)
	})
}

func (g *Guard) signedIn(r *http.Request) bool {
	values, ok := g.read(r, sessionCookie)
	return ok && len(values) == 1 && g.isOwner(values[0])
}

func (g *Guard) isOwner(email string) bool {
	return strings.EqualFold(email, g.config.Email)
}

func (g *Guard) start(w http.ResponseWriter, r *http.Request) {
	g.askGoogle(w, r, forSession, oauth2.SetAuthURLParam("prompt", "select_account"))
}

// Google only gives a key that keeps working when it asks for permission again.
func (g *Guard) connectGmail(w http.ResponseWriter, r *http.Request) {
	g.askGoogle(w, r, forGmail, oauth2.AccessTypeOffline, oauth2.ApprovalForce,
		oauth2.SetAuthURLParam("login_hint", g.config.Email),
		oauth2.SetAuthURLParam("scope", strings.Join(append(g.oauth.Scopes, mail.ReadOnly), " ")))
}

func (g *Guard) askGoogle(w http.ResponseWriter, r *http.Request, purpose string, options ...oauth2.AuthCodeOption) {
	state, verifier := oauth2.GenerateVerifier(), oauth2.GenerateVerifier()
	if err := g.write(w, attemptCookie, attemptTime, state, verifier, purpose); err != nil {
		http.Error(w, "The sign-in could not start.", http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, g.oauth.AuthCodeURL(state, append(options, oauth2.S256ChallengeOption(verifier))...), http.StatusSeeOther)
}

func (g *Guard) finish(w http.ResponseWriter, r *http.Request) {
	attempt, ok := g.read(r, attemptCookie)
	forget(w, attemptCookie)
	if !ok || len(attempt) != 3 || r.FormValue("state") != attempt[0] {
		askToSignIn(w, http.StatusBadRequest, "That sign-in was too old or not started here. Try again.")
		return
	}
	email, token, err := g.ask(r.Context(), r.FormValue("code"), attempt[1])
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
	if attempt[2] == forGmail {
		err = g.keepGmailKey(r.Context(), token)
	} else {
		err = g.write(w, sessionCookie, sessionTime, email)
	}
	if err != nil {
		slog.Error("sign-in not saved", "error", err)
		http.Error(w, "The sign-in was not saved: "+err.Error(), http.StatusInternalServerError)
		return
	}
	http.Redirect(w, r, "/", http.StatusSeeOther)
}

func (g *Guard) keepGmailKey(ctx context.Context, token *oauth2.Token) error {
	granted, _ := token.Extra("scope").(string)
	if !slices.Contains(strings.Fields(granted), mail.ReadOnly) || token.RefreshToken == "" {
		return errors.New("you did not allow this app to read your Gmail")
	}
	return g.keys.Save(ctx, token)
}

func (g *Guard) ask(ctx context.Context, code, verifier string) (email string, token *oauth2.Token, err error) {
	if code == "" {
		return "", nil, errors.New("google sent no code")
	}
	ctx = context.WithValue(ctx, oauth2.HTTPClient, g.client)
	if token, err = g.oauth.Exchange(ctx, code, oauth2.VerifierOption(verifier)); err != nil {
		return "", nil, err
	}
	email, err = emailOf(g.oauth.Client(ctx, token))
	return email, token, err
}

func emailOf(client *http.Client) (string, error) {
	response, err := client.Get(whoAmI)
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

// Google only lets an app read Gmail for longer than a week when everybody can read this.
func showPrivacy(w http.ResponseWriter, _ *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	fmt.Fprint(w, privacyHTML)
}

func askToSignIn(w http.ResponseWriter, status int, message string) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	fmt.Fprintf(w, `<!DOCTYPE html>
<html lang="en">
<head><meta charset="utf-8"><meta name="viewport" content="width=device-width"><title>Job Finder</title></head>
<body><h1>Job Finder</h1><p>A personal app to keep track of job applications.</p><p>%s</p>
<p><a href="/login">Sign in with Google</a></p><p><a href="/privacy">Privacy</a></p></body>
</html>
`, message)
}
