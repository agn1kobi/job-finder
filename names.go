package main

import (
	"regexp"
	"strings"
)

var (
	notWord   = regexp.MustCompile(`[^\p{L}\p{N}]+`)
	article   = regexp.MustCompile(`^(de|het|the) `)
	legalForm = regexp.MustCompile(`(?i)\b[bn]\.?v\.?(\s|$)`)
)

// words lowers the text and turns everything except letters and digits into
// single spaces, so "Back-end  Developer" and "back end developer" are equal.
func words(text string) string {
	return strings.TrimSpace(notWord.ReplaceAllString(strings.ToLower(text), " "))
}

// sameCompany is true for equal names, and when one name is the start of the
// other in whole words: "Example" and "Example Group B.V." are the same.
// Spaces alone make no difference: an address like @examplegroup.nl has none.
func sameCompany(a, b string) bool {
	a, b = companyWords(a), companyWords(b)
	if a == "" || b == "" {
		return false
	}
	return strings.ReplaceAll(a, " ", "") == strings.ReplaceAll(b, " ", "") ||
		strings.HasPrefix(a, b+" ") || strings.HasPrefix(b, a+" ")
}

func companyWords(name string) string {
	return article.ReplaceAllString(words(legalForm.ReplaceAllString(name, " ")), "")
}

func sameRole(a, b string) bool {
	return words(a) == words(b)
}
