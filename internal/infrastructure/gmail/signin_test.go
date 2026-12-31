package gmail

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"testing"
	"time"

	"golang.org/x/oauth2"
	"golang.org/x/oauth2/endpoints"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func clientWithOldToken(google fakeweb.Func) (*http.Client, error) {
	ctx := context.WithValue(context.Background(), oauth2.HTTPClient, &http.Client{Transport: google})
	old := &oauth2.Token{AccessToken: "old", RefreshToken: "refresh", Expiry: time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)}
	return NewClient(ctx, &oauth2.Config{ClientID: "id", Endpoint: endpoints.Google}, old)
}

func refuse(status int, reason string) fakeweb.Func {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprintf(w, `{"error": %q}`, reason)
	}
}

func TestNewClientRenewsAnOldToken(t *testing.T) {
	client, err := clientWithOldToken(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Host == "gmail.example" {
			fmt.Fprint(w, r.Header.Get("Authorization"))
			return
		}
		w.Header().Set("Content-Type", "application/json")
		fmt.Fprint(w, `{"access_token": "new", "token_type": "Bearer", "expires_in": 3600}`)
	})
	if err != nil {
		t.Fatal(err)
	}
	response, err := client.Get("https://gmail.example")
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	if got, err := io.ReadAll(response.Body); err != nil || string(got) != "Bearer new" {
		t.Errorf("got %q and %v", got, err)
	}
}

func TestNewClientSaysThatTheSignInHasEnded(t *testing.T) {
	if _, err := clientWithOldToken(refuse(http.StatusBadRequest, "invalid_grant")); !errors.Is(err, ErrSignInEnded) {
		t.Errorf("got %v", err)
	}
}

func TestNewClientDoesNotBlameTheSignInWhenGoogleIsDown(t *testing.T) {
	if _, err := clientWithOldToken(refuse(http.StatusServiceUnavailable, "down")); err == nil || errors.Is(err, ErrSignInEnded) {
		t.Errorf("got %v", err)
	}
}
