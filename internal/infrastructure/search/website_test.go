package search

import (
	"net/http"
	"slices"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func TestFindWebsiteWithProof(t *testing.T) {
	tests := []struct {
		name, company string
		web           fakeweb.Sites
		want, proof   string
	}{
		{"without general words", "Voorbeeld Technologies B.V.", fakeweb.Sites{"voorbeeld.com": `Voorbeeld Technologies`}, "https://voorbeeld.com", "name"},
		{"first two words", "Jansen Voorbeeld Kaas B.V.", fakeweb.Sites{"jansenvoorbeeld.nl": `Jansen Voorbeeld Kaas`}, "https://jansenvoorbeeld.nl", "name"},
		{"first word", "Voorbeeld Kaas B.V.", fakeweb.Sites{"voorbeeld.nl": `Voorbeeld Kaas`}, "https://voorbeeld.nl", "name"},
		{"another ending", "Voorbeeld B.V.", fakeweb.Sites{"voorbeeld.ai": `KvK 08013836`}, "https://voorbeeld.ai", "kvk"},
		{"number on the contact page", "Voorbeeld B.V.", fakeweb.Sites{
			"voorbeeld.ai":         `<a href="/contact">Contact</a>`,
			"voorbeeld.ai/contact": `KvK 0801.3836`,
		}, "https://voorbeeld.ai", "kvk"},
		{"full name on the contact page", "Voorbeeld Labs B.V.", fakeweb.Sites{
			"voorbeeld.com":         `<a href="/contact">Contact</a>`,
			"voorbeeld.com/contact": `Voorbeeld Labs`,
		}, "https://voorbeeld.com", "name"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := findWebsite(&http.Client{Transport: tt.web}, vacancy.Sponsor{Name: tt.company, KvK: "08013836"})
			if got == nil {
				t.Fatal("found no website")
			}
			if got.home.URL.String() != tt.want || got.proof != tt.proof {
				t.Errorf("got %s with proof %q, want %s with %q", got.home.URL, got.proof, tt.want, tt.proof)
			}
		})
	}
}

func TestFindWebsiteWithoutProof(t *testing.T) {
	tests := []struct {
		name, company string
		web           fakeweb.Sites
	}{
		{"only a part of the name", "Voorbeeld Technologies B.V.", fakeweb.Sites{"voorbeeld.com": `Voorbeeld`}},
		{"a name of one word", "Voorbeeld B.V.", fakeweb.Sites{"voorbeeld.ai": `Voorbeeld`}},
		{"the number inside a longer one", "Voorbeeld B.V.", fakeweb.Sites{"voorbeeld.ai": `9080138361`}},
		{"address for sale", "Voorbeeld Labs B.V.", fakeweb.Sites{"voorbeeld.com": `Voorbeeld Labs: this domain is for sale`}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := findWebsite(&http.Client{Transport: tt.web}, vacancy.Sponsor{Name: tt.company, KvK: "08013836"}); got != nil {
				t.Errorf("got %s", got.home.URL)
			}
		})
	}
}

func TestLooseGuessesLeaveOutAGeneralFirstWord(t *testing.T) {
	if got := looseGuesses("Global Voorbeeld B.V."); slices.Contains(got, "global.com") {
		t.Errorf("got %v", got)
	}
}
