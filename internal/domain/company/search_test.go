package company

import (
	"testing"
	"time"
)

func TestIsDue(t *testing.T) {
	before, after := betterSearch.Add(-time.Hour), betterSearch
	tests := map[string]struct {
		company Searched
		want    bool
	}{
		"never searched":                       {Searched{}, true},
		"searched with older rules":            {Searched{On: &before}, true},
		"searched with older rules, with jobs": {Searched{On: &before, HadJobs: true}, false},
		"searched with these rules":            {Searched{On: &after}, false},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := tt.company.IsDue(); got != tt.want {
				t.Errorf("got %v", got)
			}
		})
	}
}

func TestDue(t *testing.T) {
	if got := Due([]Searched{{On: &betterSearch}, {}}); len(got) != 1 || got[0].On != nil {
		t.Errorf("got %v", got)
	}
}

func TestImprove(t *testing.T) {
	nothing := Found{}
	website := Found{Website: "https://example.com"}
	page := Found{Website: "https://example.com", Board: Board{Kind: "page", Slug: "https://example.com/jobs"}}
	otherPage := Found{Website: "https://example.com", Board: Board{Kind: "page", Slug: "https://careers.example.com"}}
	jobSite := Found{Website: "https://example.com", Board: Board{Kind: "recruitee", Slug: "example"}}
	tests := map[string]struct{ old, found, want Found }{
		"found more":                     {nothing, page, page},
		"another page":                   {page, otherPage, otherPage},
		"the website is down":            {page, nothing, page},
		"the jobs page is down":          {page, website, page},
		"a job site is more than a page": {jobSite, page, jobSite},
		"from a page to a job site":      {page, jobSite, jobSite},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			if got := (Searched{Found: tt.old}).Improve(tt.found); got != tt.want {
				t.Errorf("got %+v, want %+v", got, tt.want)
			}
		})
	}
}
