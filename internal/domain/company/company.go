// Package company is about the companies: those on the sponsor register, and others you applied to.
package company

import (
	"errors"
	"time"
)

type Company struct {
	Board
	OtherNames  []string
	OnRegister  bool
	Website     string
	Proof       string
	Note        string
	LookedAt    *time.Time // when you looked for jobs there by hand
	WasSearched bool
	Read        *Read // nil when it has no jobs page, or one that was never read
}

func (c Company) HasPage() bool { return c.Kind != "" }

func (c Company) WebsiteIsGuess() bool { return c.Proof == "name" }

// Group is a part of all companies. Mine are those that you applied to, skipped a job of, or wrote about.
type Group string

const (
	All     Group = "all"
	Mine    Group = "mine"
	Broken  Group = "broken" // those with a jobs page that does not work anymore
	Check   Group = "toCheck"
	Refused Group = "refused" // those with a website that only answers people
)

type Counts struct{ All, Mine, Broken, Refused int }

var ErrNotFound = errors.New("this company does not exist")

var ErrCannotJoin = errors.New("only a company outside the register, without jobs of its own, can join one on the register")

// Found is what the search found out about a company.
type Found struct {
	Board
	Website string
	Proof   string
}
