package company

import (
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

func TestTechFirst(t *testing.T) {
	var companies []Searched
	for _, name := range []string{"Example Bakery", "Example Software", "Example Flowers"} {
		companies = append(companies, Searched{Found: Found{Board: Board{Sponsor: vacancy.Sponsor{Name: name}}}})
	}
	TechFirst(companies)
	for i, want := range []string{"Example Software", "Example Bakery", "Example Flowers"} {
		if got := companies[i].Sponsor.Name; got != want {
			t.Errorf("got %q in place %d, want %q", got, i, want)
		}
	}
}
