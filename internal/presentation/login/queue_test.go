package login

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestOnlyTheQueueCanAskForAPart(t *testing.T) {
	config := Config{Key: strings.Repeat("k", shortestKey)}
	other := Config{Key: strings.Repeat("x", shortestKey)}
	sign := func(config Config, path string) string {
		_, value, err := config.SignForQueue(path)
		if err != nil {
			t.Fatal(err)
		}
		return value
	}
	cookie, err := seal(config.Key, sealed{Purpose: sessionCookie, Expires: time.Now().Add(time.Hour), Values: []string{"/queue/a/1"}})
	if err != nil {
		t.Fatal(err)
	}
	for name, tt := range map[string]struct {
		signature string
		later     time.Duration
		want      int
	}{
		"signed":                    {sign(config, "/queue/a/1"), 0, http.StatusOK},
		"not signed":                {"", 0, http.StatusForbidden},
		"signed with another key":   {sign(other, "/queue/a/1"), 0, http.StatusForbidden},
		"signed for another part":   {sign(config, "/queue/a/2"), 0, http.StatusForbidden},
		"signed too long ago":       {sign(config, "/queue/a/1"), 25 * time.Hour, http.StatusForbidden},
		"signed for something else": {cookie, 0, http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			guard := New(config, nil, nil)
			guard.now = func() time.Time { return time.Now().Add(tt.later) }
			request := httptest.NewRequest(http.MethodPost, "/queue/a/1", http.NoBody)
			request.Header.Set(signatureHeader, tt.signature)
			answer := httptest.NewRecorder()
			guard.Protect(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {})).ServeHTTP(answer, request)
			if answer.Code != tt.want {
				t.Errorf("got %d", answer.Code)
			}
		})
	}
}
