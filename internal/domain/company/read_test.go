package company

import (
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

var start = time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)

// after reads the page once a day: "2" finds two jobs, "0" finds none, and "down" fails.
func after(days string) (read Read) {
	for i, day := range strings.Fields(days) {
		fetched := map[string]Fetched{"2": {Jobs: make([]vacancy.Job, 2)}, "0": {}, "down": {Err: errors.New("no answer")}}[day]
		read = read.Next(fetched, start.AddDate(0, 0, i))
	}
	return read
}

func TestIsBroken(t *testing.T) {
	for days, want := range map[string]bool{
		"2 2":              false,
		"0 0":              false,
		"2 0":              true,
		"2 0 0":            true,
		"2 0 2":            false,
		"2 down down":      false,
		"2 down down down": true,
		"down down down":   true,
		"down down down 2": false,
		"down down 2 down": false,
		"2 0 down":         false,
	} {
		t.Run(days, func(t *testing.T) {
			if got := after(days).IsBroken(); got != want {
				t.Errorf("got %v", got)
			}
		})
	}
}

func TestIsRefused(t *testing.T) {
	for problem, want := range map[string]bool{
		"https://example.com/jobs: 403 Forbidden":         true,
		"https://example.com/jobs: 429 Too Many Requests": true,
		"https://example.com/403 : 404 Not Found":         false,
		"this job site only answers people":               true,
		"":                                                false,
	} {
		t.Run(problem, func(t *testing.T) {
			if got := (Read{Problem: problem}).IsRefused(); got != want {
				t.Errorf("got %v", got)
			}
		})
	}
}

func TestSinceIsTheFirstDayThatItWentWrong(t *testing.T) {
	for days, want := range map[string]int{"2 0 0": 1, "2 down down": 1, "2 0 down": 2, "2 down 0": 2} {
		t.Run(days, func(t *testing.T) {
			if got := after(days).Since(); got == nil || !got.Equal(start.AddDate(0, 0, want)) {
				t.Errorf("got %v, want day %d", got, want)
			}
		})
	}
}

func TestSinceIsEmptyWhenAllIsWell(t *testing.T) {
	if got := after("down 0 2").Since(); got != nil {
		t.Errorf("got %v", got)
	}
}

func TestNextKeepsHowManyJobsItHad(t *testing.T) {
	if got := after("2 0 down").Jobs; got != 2 {
		t.Errorf("got %d", got)
	}
}

func TestNextKeepsTheLastProblem(t *testing.T) {
	for days, want := range map[string]string{"down": "no answer", "down 2": ""} {
		if got := after(days).Problem; got != want {
			t.Errorf("%s: got %q", days, got)
		}
	}
}
