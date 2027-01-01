package search

import (
	"math/rand/v2"
	"regexp"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

func TestHasNumber(t *testing.T) {
	for text, want := range map[string]bool{
		"KvK 12345678":          true,
		"KvK 12 34 56 78.":      true,
		"1234.5678":             true,
		"112345678":             false,
		"123456789":             false,
		"id_12345678":           false,
		"1234-5678":             false,
		"12  345678":            false,
		"1234567":               false,
		"12 12345678 is inside": true,
		"":                      false,
	} {
		if got := hasNumber(text, "12345678"); got != want {
			t.Errorf("%q: got %v", text, got)
		}
	}
}

func TestHasNumberFindsTheSameAsAPattern(t *testing.T) {
	pattern := regexp.MustCompile(`\b1[ .]?1[ .]?2[ .]?1\b`)
	random := rand.New(rand.NewPCG(1, 0))
	for range 100_000 {
		var text strings.Builder
		for range 9 {
			text.WriteByte("112 .a"[random.IntN(6)])
		}
		if got, want := hasNumber(text.String(), "1121"), pattern.MatchString(text.String()); got != want {
			t.Fatalf("%q: got %v, want %v", text.String(), got, want)
		}
	}
}

func TestIsForSale(t *testing.T) {
	for text, want := range map[string]bool{
		"This Domain is for sale":       true,
		"BUY THIS DOMAIN":               true,
		"Deze domeinnaam is te koop":    true,
		"Domain parked":                 false,
		"Parked free of charge":         true,
		"Our bread is for sale":         false,
		"Fietsen te koop in ons domein": false,
	} {
		if got := isForSale(&webpage.Page{HTML: text}); got != want {
			t.Errorf("%q: got %v", text, got)
		}
	}
}
