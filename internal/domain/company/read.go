package company

import (
	"regexp"
	"time"
)

// Read is how reading its jobs page went, the last time and before.
type Read struct {
	At           time.Time
	Jobs         int // the last time that it had any
	Problem      string
	Failures     int // in a row
	FailingSince *time.Time
	EmptySince   *time.Time
}

// One or two failures can be a website that is down for a moment.
const tooManyFailures = 3

func (r Read) IsBroken() bool {
	lostItsJobs := r.Failures == 0 && r.EmptySince != nil && r.Jobs > 0
	return r.Failures >= tooManyFailures || lostItsJobs
}

var refusal = regexp.MustCompile(`: (401|403|406|429) `)

// IsRefused is for a website that only answers people, so you have to look there yourself.
func (r Read) IsRefused() bool {
	return refusal.MatchString(r.Problem) || r.Problem == ErrOnlyPeople.Error()
}

func (r Read) Since() *time.Time {
	if r.FailingSince != nil {
		return r.FailingSince
	}
	return r.EmptySince
}

func (r Read) Next(fetched Fetched, now time.Time) Read {
	r.At = now
	if fetched.Err != nil {
		r.Problem = fetched.Err.Error()
		r.Failures++
		r.FailingSince = firstOf(r.FailingSince, now)
		return r
	}
	r.Problem, r.Failures, r.FailingSince = "", 0, nil
	if len(fetched.Jobs) > 0 {
		r.Jobs, r.EmptySince = len(fetched.Jobs), nil
	} else {
		r.EmptySince = firstOf(r.EmptySince, now)
	}
	return r
}

func firstOf(before *time.Time, now time.Time) *time.Time {
	if before != nil {
		return before
	}
	return &now
}
