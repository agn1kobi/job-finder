package search

import (
	"net/url"
	"regexp"
	"slices"
	"strings"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

var (
	sharedSite = regexp.MustCompile(`(^|\.)(linkedin|indeed|glassdoor|facebook|instagram|youtube|brandbucket)\.(com|nl)$`)
	// The makers of jobs pages. Their customers have a name in front, such as example.recruitee.com.
	makerSite = regexp.MustCompile(`^((www|careers?|jobs)\.)?(recruitee\.com|teamtailor\.com|homerun\.co|personio\.(com|de)|hibob\.com|bamboohr\.com)$`)
)

// isOfSomebodyElse is for links to a site that many companies use. What is there is not only
// about this company, unless it is the company behind that site.
func isOfSomebodyElse(address *url.URL, sponsor vacancy.Sponsor) bool {
	host := strings.ToLower(address.Hostname())
	if !sharedSite.MatchString(host) && !makerSite.MatchString(host) {
		return false
	}
	parts := strings.Split(host, ".")
	return !slices.Contains(siteNames(sponsor.Name), parts[len(parts)-2])
}
