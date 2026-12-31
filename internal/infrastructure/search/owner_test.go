package search

import (
	"net/url"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

func TestIsOfSomebodyElse(t *testing.T) {
	for _, tt := range []struct {
		name, company, address string
		want                   bool
	}{
		{"its own site", "Example B.V.", "https://example.com/jobs", false},
		{"its own page at a maker of jobs pages", "Example B.V.", "https://example.recruitee.com/", false},
		{"the maker itself", "Example B.V.", "https://recruitee.com/", true},
		{"the jobs at the maker", "Example B.V.", "https://career.teamtailor.com/jobs", true},
		{"a job site", "Example B.V.", "https://nl.indeed.com/cmp/Example", true},
		{"a domain that is for sale", "Example B.V.", "https://www.brandbucket.com/names/example", true},
		{"a job site that is the company", "LinkedIn Netherlands B.V.", "https://www.linkedin.com/", false},
		{"a name that only ends like it", "Example B.V.", "https://notlinkedin.com/", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			address, err := url.Parse(tt.address)
			if err != nil {
				t.Fatal(err)
			}
			if got := isOfSomebodyElse(address, vacancy.Sponsor{Name: tt.company}); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
