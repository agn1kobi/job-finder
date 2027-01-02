package vacancy

import "regexp"

// The towns on the last lines are whole words, because "medewerker" has "ede" in it. Towns that are also
// a normal word, such as Best, Houten and Oss, are left out.
var netherlands = regexp.MustCompile(`(?i)netherlands|nederland|amsterdam|rotterdam|utrecht|eindhoven|delft|the hague|den haag|veldhoven|enschede|leiden|nijmegen|maastricht|groningen|hilversum|breda|tilburg|den bosch|arnhem|haarlem` +
	`|\b(north|south|noord|zuid)[ -](holland|brabant)\b|\b(gelderland|overijssel|flevoland|friesland|drenthe)\b` +
	`|\b(alkmaar|almelo|almere|alphen aan den rijn|amersfoort|amstelveen|apeldoorn|assen|barendrecht|barneveld|beverwijk|bilthoven|bunnik|bussum|capelle aan den ijssel|culemborg|de bilt|deventer|diemen|doetinchem|dordrecht|drachten|ede|emmen)\b` +
	`|\b(gorinchem|gouda|gravenhage|harderwijk|heerenveen|heerlen|helmond|hengelo|hertogenbosch|hoofddorp|hoogeveen|hoorn|ijmuiden|katwijk|leeuwarden|leidschendam|lelystad|leusden|maarssen|meppel|middelburg|naarden|nieuwegein|noordwijk)\b` +
	`|\b(oldenzaal|papendrecht|purmerend|ridderkerk|rijswijk|roermond|roosendaal|schiedam|schiphol|sittard|terneuzen|tiel|veenendaal|veghel|venlo|vlaardingen|vlissingen|voorburg|waalwijk|wageningen|weert|woerden|zaandam|zaltbommel|zeist|zoetermeer|zutphen|zwolle)\b`)

func InNetherlands(job Job) bool {
	return netherlands.MatchString(job.Location)
}

func DutchPlace(text string) string {
	return netherlands.FindString(text)
}

// CouldFit also has the wanted jobs of which the place is not known yet.
func CouldFit(jobs []Job) []Job {
	var could []Job
	for _, job := range jobs {
		if IsWanted(job.Role) && (job.Location == "" || InNetherlands(job)) {
			could = append(could, job)
		}
	}
	return could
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
