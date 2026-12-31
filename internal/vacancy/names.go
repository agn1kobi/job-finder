package vacancy

import (
	"regexp"
	"strings"
	"unicode"
)

var (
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
	// Without a regular expression, because the page does this very often.
	return strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}), " ")
}

// otherNames has companies that send email under the name of their parent.
var otherNames = map[string]string{"relx": "elsevier"}

// CompanyName is a name that is ready to compare. Making one takes much longer
// than comparing two, so keep it when you compare a name many times.
type CompanyName struct {
	joined string // the way a web address has it: without spaces
	words  string // without "de" or "the" in front
}

// NameOf prepares the name of a company.
func NameOf(name string) CompanyName {
	words := Words(WithoutLegalForm(name))
	if usual, found := otherNames[strings.ReplaceAll(words, " ", "")]; found {
		words = usual
	}
	return CompanyName{joined: strings.ReplaceAll(words, " ", ""), words: article.ReplaceAllString(words, "")}
}

// Same is true for equal names, and when one name is the start of the other in
// whole words: "Example" and "Example Group B.V." are the same. Spaces alone
// make no difference: an address like @examplegroup.nl has none.
func (a CompanyName) Same(b CompanyName) bool {
	if a.words == "" || b.words == "" {
		return false
	}
	return a.joined == b.joined || // @devoorbeeld.nl keeps the "de"
		strings.ReplaceAll(a.words, " ", "") == strings.ReplaceAll(b.words, " ", "") ||
		strings.HasPrefix(a.words, b.words+" ") || strings.HasPrefix(b.words, a.words+" ")
}

// SameCompany compares two names once.
func SameCompany(a, b string) bool {
	return NameOf(a).Same(NameOf(b))
}

// SameRole is true for titles that differ only in case and punctuation.
func SameRole(a, b string) bool {
	return Words(a) == Words(b)
}
