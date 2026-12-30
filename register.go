package main

import "io"

// ParseRegister is step 1. It reads the IND register page and returns every
// company in its table, in page order. The heading row is not a company.
func ParseRegister(page io.Reader) ([]Sponsor, error) {
	return nil, errNotSolved
}
