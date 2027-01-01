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

func WithoutLegalForm(name string) string {
	return legalForm.ReplaceAllString(name, " ")
}

func Words(text string) string {
	// No regular expression, because this runs for every application and email.
	return strings.Join(strings.FieldsFunc(strings.ToLower(text), func(r rune) bool {
		return !unicode.IsLetter(r) && !unicode.IsNumber(r)
	}), " ")
}

var otherNames = map[string]string{"relx": "elsevier", "elasticsearch": "elastic"}

type CompanyName struct {
	joined string
	words  string
}

func NameOf(name string) CompanyName {
	words := Words(WithoutLegalForm(name))
	if usual, found := otherNames[strings.ReplaceAll(words, " ", "")]; found {
		words = usual
	}
	return CompanyName{joined: strings.ReplaceAll(words, " ", ""), words: article.ReplaceAllString(words, "")}
}

// Equal is for the same name, when a longer one could be another company.
func (a CompanyName) Equal(b CompanyName) bool {
	if a.words == "" || b.words == "" {
		return false
	}
	return a.joined == b.joined || strings.ReplaceAll(a.words, " ", "") == strings.ReplaceAll(b.words, " ", "")
}

func (a CompanyName) Same(b CompanyName) bool {
	if a.words == "" || b.words == "" {
		return false
	}
	return a.Equal(b) || strings.HasPrefix(a.words, b.words+" ") || strings.HasPrefix(b.words, a.words+" ")
}

func SameCompany(a, b string) bool {
	return NameOf(a).Same(NameOf(b))
}

func SameRole(a, b string) bool {
	return Words(a) == Words(b)
}
