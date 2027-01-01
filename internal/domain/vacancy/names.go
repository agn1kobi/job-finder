package vacancy

import (
	"net/url"
	"regexp"
	"slices"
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

// IsAddressOf finds the name of a company in an address: https://examplebv.recruitee.com/o/1 is of
// Example, also when another company links to it. Short names are left out, because they match by chance.
func IsAddressOf(address, company string) bool {
	name := NameOf(company).joined
	link, err := url.Parse(address)
	if err != nil || len(name) < 4 {
		return false
	}
	first, _, _ := strings.Cut(strings.TrimPrefix(link.Path, "/"), "/")
	return slices.ContainsFunc(append(strings.Split(link.Hostname(), "."), first), func(part string) bool {
		found := strings.ReplaceAll(Words(part), " ", "")
		return found == name || found == name+"bv"
	})
}

func SameRole(a, b string) bool {
	return RoleKey(a) == RoleKey(b)
}

// RoleKey is the same for titles with the same words in another order, such as "Developer, Backend".
func RoleKey(title string) string {
	words := strings.Fields(Words(title))
	slices.Sort(words)
	return strings.Join(slices.Compact(words), " ")
}
