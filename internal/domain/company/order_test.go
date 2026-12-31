package company

import (
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

func TestTechFirst(t *testing.T) {
	sponsors := []vacancy.Sponsor{{Name: "Example Bakery"}, {Name: "Example Software"}, {Name: "Example Flowers"}}
	TechFirst(sponsors)
	for i, want := range []string{"Example Software", "Example Bakery", "Example Flowers"} {
		if sponsors[i].Name != want {
			t.Errorf("got %q in place %d, want %q", sponsors[i].Name, i, want)
		}
	}
}
