package company

import (
	"errors"
	"testing"
	"time"
)

func TestWebsiteAddress(t *testing.T) {
	for typed, want := range map[string]string{
		" example.com ":             "https://example.com",
		"http://example.com":        "http://example.com",
		"https://example.com/jobs/": "https://example.com/jobs/",
	} {
		t.Run(typed, func(t *testing.T) {
			if got, err := WebsiteAddress(typed); err != nil || got != want {
				t.Errorf("got %q and %v, want %q", got, err, want)
			}
		})
	}
}

func TestNotAWebsite(t *testing.T) {
	for _, typed := range []string{"", "example", "two words.com", "ftp://example.com", "javascript://example.com", "127.0.0.1", "http://[::1]/", "metadata.google.internal", "https://me:secret@example.com"} {
		t.Run(typed, func(t *testing.T) {
			if got, err := WebsiteAddress(typed); !errors.Is(err, ErrBadWebsite) {
				t.Errorf("got %q and %v", got, err)
			}
		})
	}
}

func TestASearchLeavesMyWebsiteAlone(t *testing.T) {
	longAgo := time.Date(2020, 1, 1, 0, 0, 0, 0, time.UTC)
	if (Searched{Found: Found{Proof: ProofYou}, On: &longAgo}).IsDue() {
		t.Error("it would be replaced")
	}
}
