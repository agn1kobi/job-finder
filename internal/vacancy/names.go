package vacancy

import (
	"regexp"
	"strings"
)

var (
	notWord   = regexp.MustCompile(`[^\p{L}\p{N}]+`)
	article   = regexp.MustCompile(`^(de|het|the) `)
	legalForm = regexp.MustCompile(`(?i)\b[bn]\.?v\.?(\s|$)`)
)

// WithoutLegalForm drops B.V. and N.V. from the name of a company.
func WithoutLegalForm(name string) string {
	return legalForm.ReplaceAllString(name, " ")
}

// Words lowers the text and turns everything except letters and digits into
// single spaces, so "Back-end  Developer" and "back end developer" are equal.
func Words(text string) string {
	return strings.TrimSpace(notWord.ReplaceAllString(strings.ToLower(text), " "))
}

// otherNames has companies that send email under the name of their parent.
var otherNames = map[string]string{"relx": "elsevier"}

func usualName(name string) string {
	if usual, found := otherNames[joined(name)]; found {
		return usual
	}
	return name
}

// SameCompany is true for equal names, and when one name is the start of the
// other in whole words: "Example" and "Example Group B.V." are the same.
// Spaces alone make no difference: an address like @examplegroup.nl has none.
func SameCompany(a, b string) bool {
	a, b = usualName(a), usualName(b)
	if a, b := joined(a), joined(b); a != "" && a == b {
		return true // before we drop "de", because @devoorbeeld.nl keeps it
	}
	a, b = companyWords(a), companyWords(b)
	if a == "" || b == "" {
		return false
	}
	return strings.ReplaceAll(a, " ", "") == strings.ReplaceAll(b, " ", "") ||
		strings.HasPrefix(a, b+" ") || strings.HasPrefix(b, a+" ")
}

// joined is the name the way a web address has it: without spaces.
func joined(name string) string {
	return strings.ReplaceAll(Words(WithoutLegalForm(name)), " ", "")
}

func companyWords(name string) string {
	return article.ReplaceAllString(Words(WithoutLegalForm(name)), "")
}

// SameRole is true for titles that differ only in case and punctuation.
func SameRole(a, b string) bool {
	return Words(a) == Words(b)
}
