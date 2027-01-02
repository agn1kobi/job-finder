package company

import (
	"cmp"
	"slices"
)

// NeedsCheck is for a company that likely has a job for you, while its jobs could not be read.
func (c Company) NeedsCheck() bool {
	isLikely := techName.MatchString(c.Sponsor.Name) || c.Read != nil && c.Read.IsRefused()
	return c.OnRegister && c.WasSearched && isLikely && c.trouble() != none && !c.isLookedAt()
}

// A jobs page that stops working after you looked has to be looked at again.
func (c Company) isLookedAt() bool {
	if c.LookedAt == nil {
		return false
	}
	return c.Read == nil || c.Read.Since() == nil || c.Read.Since().Before(*c.LookedAt)
}

// trouble is why the jobs of a company are not known. The ones that most likely have jobs come first.
type trouble int

const (
	none trouble = iota
	lostItsJobs
	unreadable
	empty
	withoutPage
	withoutWebsite
)

func (c Company) trouble() trouble {
	switch {
	case c.Website == "" && !c.HasPage():
		return withoutWebsite
	case !c.HasPage():
		return withoutPage
	case c.Read == nil:
		return none // it is read the next time
	case c.Read.IsBroken() && c.Read.Jobs > 0:
		return lostItsJobs
	case c.Read.IsBroken() || c.Read.IsRefused():
		return unreadable
	case c.Read.EmptySince != nil && c.Read.Failures == 0:
		return empty
	}
	return none
}

func ToCheck(companies []Company) []Company {
	var found []Company
	for _, one := range companies {
		if one.NeedsCheck() {
			found = append(found, one)
		}
	}
	slices.SortStableFunc(found, func(a, b Company) int { return cmp.Compare(a.trouble(), b.trouble()) })
	return found
}
