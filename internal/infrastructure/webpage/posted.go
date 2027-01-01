package webpage

import (
	"regexp"
	"time"
)

// Websites have this for search engines, and some leave out the zeros, such as 2026-11-4.
var datePosted = regexp.MustCompile(`"datePosted"\s*:\s*"(\d{4}-\d{1,2}-\d{1,2})`)

// PostedOn is zero when the page does not say when its job was posted. A page with several dates is a
// list of jobs, so then nobody knows which date is the right one.
func PostedOn(page *Page) time.Time {
	var posted time.Time
	for _, match := range datePosted.FindAllStringSubmatch(page.HTML, -1) {
		day, err := time.Parse("2006-1-2", match[1])
		if err != nil || !posted.IsZero() && !day.Equal(posted) {
			return time.Time{}
		}
		posted = day
	}
	return posted
}
