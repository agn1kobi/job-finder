package vacancy

import (
	"slices"
	"testing"
)

func TestWithoutCompaniesDropsEveryJobThere(t *testing.T) {
	jobs := []Job{{Company: "Example B.V.", Role: "Developer"}, {Company: "Other", Role: "Developer"}, {Company: "Example", Role: "Tester"}}
	if got := WithoutCompanies(jobs, []string{"example"}); !slices.Equal(got, jobs[1:2]) {
		t.Errorf("got %v, want only the job at Other", got)
	}
}
