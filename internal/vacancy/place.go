package vacancy

import "regexp"

var netherlands = regexp.MustCompile(`(?i)netherlands|nederland|amsterdam|rotterdam|utrecht|eindhoven|delft|the hague|den haag|veldhoven|enschede|leiden|nijmegen|maastricht|groningen|hilversum|breda|tilburg|den bosch|arnhem|haarlem`)

// InNetherlands looks at the location text, because boards write it freely.
func InNetherlands(job Job) bool {
	return netherlands.MatchString(job.Location)
}

// DutchPlace returns the first Dutch place, or the country, that a text names.
func DutchPlace(text string) string {
	return netherlands.FindString(text)
}

// Fitting keeps the technical jobs in the Netherlands.
func Fitting(jobs []Job) []Job {
	var fits []Job
	for _, job := range jobs {
		if InNetherlands(job) && IsWanted(job.Role) {
			fits = append(fits, job)
		}
	}
	return fits
}
