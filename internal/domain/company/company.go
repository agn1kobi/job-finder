// Package company is about the companies: those on the sponsor register, and others you applied to.
package company

import (
	"errors"
	"time"
)

type Company struct {
	Board
	OtherNames []string
	OnRegister bool
	Website    string
	Proof      string
	Note       string
	Read       *Read // nil when it has no jobs page, or one that was never read
}

func (c Company) HasPage() bool { return c.Kind != "" }

func (c Company) WebsiteIsGuess() bool { return c.Proof == "name" }

// Group is a part of all companies. Mine are those that you applied to, skipped a job of, or wrote about.
type Group string

const (
	All    Group = "all"
	Mine   Group = "mine"
	Broken Group = "broken" // those with a jobs page that does not work anymore
)

type Counts struct{ All, Mine, Broken int }

// Read is what happened the last time that its jobs page was read.
type Read struct {
	At      time.Time
	Jobs    int // the last time that it had any
	Problem string
	Since   *time.Time // when it became empty or started to fail
}

var ErrNotFound = errors.New("this company does not exist")

var ErrCannotJoin = errors.New("only a company outside the register, without jobs of its own, can join one on the register")

// Found is what the search found out about a company.
type Found struct {
	Board
	Website string
	Proof   string
}

// BrokenBoard is a board that had jobs before, or that cannot be read anymore.
type BrokenBoard struct {
	Board
	Before  int
	Problem string
	Since   time.Time
}

type Note struct {
	Company string
	Text    string
}
