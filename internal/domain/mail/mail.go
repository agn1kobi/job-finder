package mail

import (
	"encoding/json"
	"regexp"
	"strings"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

type Result string

const (
	NoResult  Result = ""
	Waiting   Result = "waiting"
	Interview Result = "interviewing"
	Rejected  Result = "rejected"
)

type Email struct {
	ID          string
	FromName    string
	FromAddress string
	Subject     string
	Body        string
	Date        time.Time
}

type Message struct {
	ThreadID string
	Email    Email
	Raw      json.RawMessage
}

type Update struct {
	Company  string
	Role     string
	Result   Result
	Email    Email
	ChosenID string // the application that you said it is about

	EarlierID        string // the application that it was put at before
	Ignored          bool   // you said that it does not count
	IsCompanyGuessed bool   // from a sender who can also be a person
}

// Linked is an email in the history of an application.
type Linked struct {
	ID       string
	SentAt   time.Time
	FromName string
	Subject  string
	Result   string
}

var (
	rejection = regexp.MustCompile(`(?i)` + strings.Join([]string{
		`regret to inform`,
		`\bnot (\w+ ){0,4}invit(e|ing) you\b`,
		`nodigen (we|wij) (je|jou|u) .{0,20}niet uit`,
		`(not|unable to) (to )?(be )?(able to )?(mov(e|ing) forward|proceed(ing)?|progress(ing)?|continu(e|ing))`,
		`(proceed|move forward|continue|pursue) (with )?(an)?other candidates?`,
		`(proceed|move forward) with candidates (who|whose)`,
		`(have|has) not been (selected|shortlisted)`,
		`position has been filled`,
		`niet (verder|uit te nodigen|zullen uitnodigen|voortzetten|door te gaan)`,
		`(verder|door) te gaan met (andere )?kandidaten`,
		`(moeten|spijt) .{0,40}(mededelen|meedelen|afwijzen|teleurstellen)`,
	}, "|"))

	interview = regexp.MustCompile(`(?i)` + strings.Join([]string{
		`invite you (to|for) .{0,40}(interview|call|conversation|meeting)`,
		`schedule (your|an|the) .{0,20}(interview|call)`,
		`(nodigen|uitnodigen) .{0,60}(gesprek|kennismaking)`,
	}, "|"))

	confirmation = regexp.MustCompile(`(?i)` + strings.Join([]string{
		`(thank you|thanks) (so much |very much )?for (your application|applying|submitting your application)`,
		`(received|receipt of) your (job )?application`,
		`your (job )?application .{0,80}(has been|was) (successfully )?(submitted|received|sent)`,
		`(bedankt|dank|dank je wel|dank u wel) voor (je|jouw|uw) sollicitatie`,
		`leuk dat je .{0,20}(gesolliciteerd|solliciteert)`,
		`sollicitatie .{0,40}(goed )?ontvangen`,
	}, "|"))

	// "If we decide not to move forward, we will let you know" is no rejection. It
	// stops at the next comma or "and", because the real news can follow it.
	maybe = regexp.MustCompile(`(?i)` + strings.Join([]string{
		`[^.!?]*(not|n['’]t) (hear|heard) [^.!?]*`,
		`[^.!?]*niets (van ons )?(hoort|hoor|gehoord|horen)[^.!?]*`,
		`\b(if|whether|in case|should|mocht|mochten|indien|als) (or not )?(we|you|your|wij|je|jij|u|jouw|uw)\b.*?([.,;!?]| and | but | en | maar |$)`,
	}, "|"))

	// "If your profile fits, we will schedule an interview" is no invitation. Here
	// the "if" decides about the rest of the sentence, so all of it goes.
	maybeInterview = regexp.MustCompile(`(?i)` + strings.Join([]string{
		`\b(if|when|once|should) (we|you|your|there) [^.!?]*(\bwill|['’]ll|\bmay)\b[^.!?]*`,
		`\bwhether (or not )?(we|you) [^.!?]*`,
		`\b(of|die) (we|wij) [^.!?]*`,
	}, "|"))
)

func ReadResult(text string) Result {
	switch {
	case rejection.MatchString(maybe.ReplaceAllString(text, " ")):
		return Rejected
	case interview.MatchString(maybeInterview.ReplaceAllString(text, " ")):
		return Interview
	case confirmation.MatchString(text):
		return Waiting
	}
	return NoResult
}

var roleNames = []*regexp.Regexp{
	regexp.MustCompile(`(?i)^([^.!?:]{3,80}?) [-–—|] (?:bedankt|dank|je sollicitatie|jouw sollicitatie|thank|application|your application)`),
	regexp.MustCompile(`(?i)^(?:bedankt voor je sollicitatie|application confirmation|your application) ?[-–—:] ([^.!?:]{3,80}?)(?: [-–—|] |$)`),
	regexp.MustCompile(`(?i)(?:position|role|job|function|vacancy) of (?:an? )?([^.!?:]{3,80}?)(?: \(m/[vf]| at | here at | position| role| with | has | and |[.,!?]|$)`),
	regexp.MustCompile(`(?i)(?:for|to|in) (?:the|our) ([^.!?:]{3,80}?) (?:position|role|vacancy|job opening|job)\b`),
	regexp.MustCompile(`(?i)(?:functie|vacature|rol)(?: van| als)? ([^.!?:]{3,80}?)(?: \(m/v| bij | hebben | goed |[.,!?]|$)`),
	regexp.MustCompile(`(?i)gesolliciteerd (?:voor|als) ([^.!?:]{3,80}?)(?: \(| bij |[.,!?]|$)`),
	regexp.MustCompile(`(?i)application (?:for|as) (?:an? )?([^.!?:]{3,80}?)(?: at | with | has |[.,!?]|$)`),
}

// The patterns also take words around a title, and half of what is between brackets.
var (
	beforeTitle = regexp.MustCompile(`(?i)^((the|our|a|an) )?((position|role|job|vacancy|function)( of| as)? )?((the|a|an) )?`)
	afterTitle  = regexp.MustCompile(`(?i)( (shortly|ontvangen|compleet|in goede orde.*)| *\([^)]*)$`)
)

func cleanTitle(title string) string {
	title = afterTitle.ReplaceAllString(beforeTitle.ReplaceAllString(title, ""), "")
	return strings.Trim(title, ` "'“”‘’-–|\`)
}

func FindRole(email Email) string {
	for _, text := range []string{email.Subject, email.Body} {
		for _, pattern := range roleNames {
			for _, match := range pattern.FindAllStringSubmatch(text, -1) {
				role := cleanTitle(match[1])
				if vacancy.LooksTechnical(role) {
					return role
				}
			}
		}
	}
	return ""
}

var (
	senderNoise = regexp.MustCompile(`(?i)\b(talent acquisition|hiring|recruiting|recruitment|recruiter|careers?|jobs|hr|talent|team|no.?reply|workday|noreply|notifications?|admin)\b`)

	companyName = regexp.MustCompile(`(?:\bat|\bbij|\bjoining|interest in|applying to|application to|application with)(?: de| the)? ([\p{Lu}0-9][\p{L}\p{N}_&.'’-]*(?: (?:[\p{Lu}0-9][\p{L}\p{N}_&.'’-]*|&|van|de|of))*)`)

	mailServices = regexp.MustCompile(`(?i)greenhouse|recruitee|ashbyhq|lever\.co|workday|workable|personio|pinpoint|bamboohr|hibob|breezy|carerix|successfactors|icims|talent-soft|broadbean|onecruiter|idibu|starred|\bjoin\.com|yello\.co|smartrecruiters|teamtailor|jobvite|homerun|hroffice|jobylon|linkedin|indeed|gmail`)
)

func FindCompany(email Email) (company string, guessed bool) {
	inText := companyInText(email)
	_, domain, _ := strings.Cut(email.FromAddress, "@")
	if domain != "" && !mailServices.MatchString(domain) {
		name := domainName(domain)
		if strings.Contains(inText, " ") && vacancy.NameOf(inText).Equal(vacancy.NameOf(name)) {
			return inText, false // the same name, but with its spaces
		}
		return name, false
	}
	if inText != "" {
		return inText, false
	}
	return companyInSender(email.FromName)
}

func companyInText(email Email) string {
	for _, text := range []string{email.Subject, email.Body} {
		if match := companyName.FindStringSubmatch(text); match != nil {
			name, _, _ := strings.Cut(match[1], ". ")
			name = strings.TrimRight(name, ".'’ ")
			if len(name) > 1 && !vacancy.LooksTechnical(name) {
				return name
			}
		}
	}
	return ""
}

// "Anna - Example" and "Example Recruitment" name a company. Only "Anna Smith" can be a person.
func companyInSender(sender string) (company string, guessed bool) {
	name, _, _ := strings.Cut(sender, "/")
	if _, company, found := strings.Cut(name, " - "); found {
		name = company
	}
	name = senderNoise.ReplaceAllString(name, " ")
	name = strings.Trim(strings.Join(strings.Fields(name), " "), " -|/@")
	if vacancy.LooksTechnical(name) {
		return "", true
	}
	return name, name == sender
}

func domainName(domain string) string {
	labels := strings.Split(domain, ".")
	labels = labels[:len(labels)-1]
	if last := len(labels) - 1; last > 0 && len(labels[last]) <= 2 {
		labels = labels[:last]
	}
	if len(labels) == 0 {
		return ""
	}
	return strings.TrimSpace(strings.TrimPrefix(labels[len(labels)-1], "werkenbij"))
}

var aboutApplication = regexp.MustCompile(`(?i)\b(application|applying|applied|interview|kandidaten)\b|sollicit`)

const jobAlerts = "jobalerts-noreply@linkedin.com"

func IsAboutApplication(email Email) bool {
	return email.FromAddress != jobAlerts && aboutApplication.MatchString(email.Subject+" "+email.Body)
}

func ReadUpdates(emails []Email) []Update {
	var updates []Update
	for _, email := range emails {
		if !IsAboutApplication(email) {
			continue
		}
		result := ReadResult(email.Subject + ". " + email.Body)
		if result == NoResult {
			continue
		}
		company, guessed := FindCompany(email)
		updates = append(updates, Update{Company: company, IsCompanyGuessed: guessed, Role: FindRole(email), Result: result, Email: email})
	}
	return updates
}
