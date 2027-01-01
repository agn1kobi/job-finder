package company

import "time"

// betterSearch is the day that the search for websites got its present rules. Move it when the
// rules get better, and the companies without jobs are searched again.
var betterSearch = time.Date(2027, 1, 1, 0, 0, 0, 0, time.UTC)

// Searched is what the last search found out about a company.
type Searched struct {
	Found
	On      *time.Time // nil when it was never searched
	HadJobs bool
}

// IsDue leaves a company alone when you filled in its website, or when its jobs page ever had a
// job: that page is the right one.
func (s Searched) IsDue() bool {
	return s.Proof != ProofYou && (s.On == nil || !s.HadJobs && s.On.Before(betterSearch))
}

func Due(all []Searched) []Searched {
	var due []Searched
	for _, one := range all {
		if one.IsDue() {
			due = append(due, one)
		}
	}
	return due
}

// Improve keeps what was known when the new search found less, because a website can be down for a moment.
func (s Searched) Improve(found Found) Found {
	if found.Website == "" {
		return s.Found
	}
	if found.Kind == "" || found.Kind == "page" && s.Kind != "" && s.Kind != "page" {
		found.Board = s.Board
	}
	return found
}
