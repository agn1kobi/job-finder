package database

import "strings"

// CleanText drops what Postgres refuses in a text: zero bytes, and letters in
// an old encoding.
func CleanText(text string) string {
	return strings.ToValidUTF8(strings.ReplaceAll(text, "\x00", ""), "\uFFFD")
}
