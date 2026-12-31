package web

import (
	"bytes"
	"context"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

type fakeGuard struct{ open bool }

func (g fakeGuard) Protect(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if !g.open {
			http.Error(w, "closed", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}

func visit(web *Server, guard Guard, method, path string, headers ...string) *httptest.ResponseRecorder {
	request := httptest.NewRequest(method, "https://jobs.example"+path, nil)
	for i := 0; i < len(headers); i += 2 {
		request.Header.Set(headers[i], headers[i+1])
	}
	answer := httptest.NewRecorder()
	web.onlineHandler(guard).ServeHTTP(answer, request)
	return answer
}

func TestOnlineEverythingIsBehindTheGuard(t *testing.T) {
	web := newServer()
	for _, path := range []string{"/", "/proposals", "/api/applications", "/assets/app-1.js"} {
		if got := visit(web, fakeGuard{}, http.MethodGet, path).Code; got != http.StatusUnauthorized {
			t.Errorf("%s: got %d without signing in", path, got)
		}
	}
	page := visit(web, fakeGuard{open: true}, http.MethodGet, "/")
	if page.Code != http.StatusOK || !strings.Contains(page.Body.String(), "Job finder") {
		t.Errorf("signed in: got %d", page.Code)
	}
	if page.Header().Get("Cache-Control") != "no-store" || page.Header().Get("Content-Security-Policy") == "" {
		t.Errorf("got headers %v", page.Header())
	}
}

func TestOnlineAnotherWebsiteCannotClick(t *testing.T) {
	answer := visit(newServer(), fakeGuard{open: true}, http.MethodPost, "/api/jobs/find", "Sec-Fetch-Site", "cross-site")
	if answer.Code != http.StatusForbidden {
		t.Errorf("got %d, want 403", answer.Code)
	}
}

func TestTheLogHasNoSecrets(t *testing.T) {
	var log bytes.Buffer
	before := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	defer slog.SetDefault(before)
	visit(newServer(), fakeGuard{}, http.MethodGet, "/login/callback?code=secret")
	if !strings.Contains(log.String(), "path=/login/callback status=401") || strings.Contains(log.String(), "secret") {
		t.Errorf("got %s", log.String())
	}
}

func TestServeOnlineStops(t *testing.T) {
	ctx, stop := context.WithCancel(context.Background())
	done := make(chan error, 1)
	go func() { done <- newServer().ServeOnline(ctx, "0", fakeGuard{}, fakeGmail{}) }()
	time.AfterFunc(100*time.Millisecond, stop)
	select {
	case err := <-done:
		if err != nil {
			t.Error(err)
		}
	case <-time.After(20 * time.Second):
		t.Error("the server does not stop")
	}
}

type fakeGmail time.Time

func (g fakeGmail) ConnectedSince(context.Context) (time.Time, error) { return time.Time(g), nil }
