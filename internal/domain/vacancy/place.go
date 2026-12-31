package vacancy

import "regexp"

var netherlands = regexp.MustCompile(`(?i)netherlands|nederland|amsterdam|rotterdam|utrecht|eindhoven|delft|the hague|den haag|veldhoven|enschede|leiden|nijmegen|maastricht|groningen|hilversum|breda|tilburg|den bosch|arnhem|haarlem`)

func InNetherlands(job Job) bool {
	return netherlands.MatchString(job.Location)
}

func DutchPlace(text string) string {
	return netherlands.FindString(text)
}

func Fitting(jobs []Job) []Job {
	var fits []Job
	for _, job := range jobs {
		if InNetherlands(job) && IsWanted(job.Role) {
			fits = append(fits, job)
		}
	}
	return fits
}
