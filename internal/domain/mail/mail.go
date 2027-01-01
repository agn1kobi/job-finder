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
	regexp.MustCompile(`(?i)(?:position|role|job|function|vacancy) of (?:an? )?([^.!?:]{3,80}?)(?: \(m/[vf]| at | here at | position| role| with | has | and |[.,!?]|$)`),
	regexp.MustCompile(`(?i)(?:for|to|in) (?:the|our) ([^.!?:]{3,80}?) (?:position|role|vacancy|job opening|job)\b`),
	regexp.MustCompile(`(?i)(?:functie|vacature|rol)(?: van| als)? ([^.!?:]{3,80}?)(?: \(m/v| bij | hebben | goed |[.,!?]|$)`),
	regexp.MustCompile(`(?i)gesolliciteerd (?:voor|als) ([^.!?:]{3,80}?)(?: \(| bij |[.,!?]|$)`),
	regexp.MustCompile(`(?i)application (?:for|as) (?:an? )?([^.!?:]{3,80}?)(?: at | with | has |[.,!?]|$)`),
}

func FindRole(email Email) string {
	for _, text := range []string{email.Subject, email.Body} {
		for _, pattern := range roleNames {
			for _, match := range pattern.FindAllStringSubmatch(text, -1) {
				role := strings.Trim(match[1], ` "'“”‘’-–|`)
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

	companyName = regexp.MustCompile(`(?:\bat|\bbij|\bjoining|interest in|applying to|application to|application with)(?: de| the)? ([A-Z0-9][\w&.'’-]*(?: (?:[A-Z0-9][\w&.'’-]*|&|van|de|of))*)`)

	mailServices = regexp.MustCompile(`(?i)greenhouse|recruitee|ashbyhq|lever\.co|workday|workable|personio|pinpoint|bamboohr|hibob|breezy|carerix|successfactors|talent-soft|broadbean|onecruiter|idibu|starred|\bjoin\.com|yello\.co|smartrecruiters|teamtailor|jobvite|homerun|hroffice|jobylon|linkedin|indeed|gmail`)
)

func FindCompany(email Email) string {
	_, domain, _ := strings.Cut(email.FromAddress, "@")
	if domain != "" && !mailServices.MatchString(domain) {
		return domainName(domain)
	}
	for _, text := range []string{email.Subject, email.Body} {
		if match := companyName.FindStringSubmatch(text); match != nil {
			name, _, _ := strings.Cut(match[1], ". ")
			name = strings.TrimRight(name, ".'’ ")
			if !vacancy.LooksTechnical(name) {
				return name
			}
		}
	}
	name, _, _ := strings.Cut(email.FromName, "/")
	if _, company, found := strings.Cut(name, " - "); found {
		name = company
	}
	name = senderNoise.ReplaceAllString(name, " ")
	return strings.Trim(strings.Join(strings.Fields(name), " "), " -|/@")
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
	return strings.TrimPrefix(labels[len(labels)-1], "werkenbij")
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
		updates = append(updates, Update{Company: FindCompany(email), Role: FindRole(email), Result: result, Email: email})
	}
	return updates
}
