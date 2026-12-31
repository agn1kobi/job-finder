package database

import "strings"

// Postgres refuses zero bytes and invalid UTF-8.
func CleanText(text string) string {
	return strings.ToValidUTF8(strings.ReplaceAll(text, "\x00", ""), "\uFFFD")
}
