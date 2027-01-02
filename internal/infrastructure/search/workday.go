package search

import (
	"regexp"
	"strings"

	"github.com/agn1kobi/job-finder/internal/infrastructure/webpage"
)

var workdayLink = regexp.MustCompile(`([\w-]+\.wd\d+\.myworkdayjobs\.com)/(?:[a-z]{2}-[A-Za-z]{2}/)?([\w-]+)`)

// workdaySite is where a company has its jobs on Workday, without the language.
func workdaySite(pages []*webpage.Page) string {
	for _, page := range pages {
		if !strings.Contains(page.HTML, "myworkdayjobs.com") { // patterns are slow on a large page
			continue
		}
		if match := workdayLink.FindStringSubmatch(page.HTML); match != nil {
			return match[1] + "/" + match[2]
		}
	}
	return ""
}
