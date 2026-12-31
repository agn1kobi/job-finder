package health

import (
	"slices"
	"testing"
	"time"
)

var now = time.Date(2026, 12, 30, 12, 0, 0, 0, time.UTC)

// history builds the earlier downloads of jobs, oldest first.
type history []Run

func (h history) worked(ago time.Duration, found int) history {
	return append(h, Run{FinishedAt: now.Add(-ago), Found: found})
}

func (h history) failed(ago time.Duration, problem string) history {
	return append(h, Run{FinishedAt: now.Add(-ago), Problem: problem})
}

func (h history) read() History {
	var all History
	for _, run := range slices.Backward(h) {
		all.Last = append(all.Last, run)
		if run.Problem == "" {
			all.Worked = append(all.Worked, run)
		}
	}
	all.Last, all.Worked = all.Last[:min(1, len(all.Last))], all.Worked[:min(2, len(all.Worked))]
	return all
}

func (h history) status() Status {
	return Report(map[Command]History{Fetch: h.read()}, now)[1]
}

func TestReportWhenAllIsWell(t *testing.T) {
	tests := []struct {
		name string
		runs history
		want string
	}{
		{"fresh", history{}.worked(time.Minute, 100), "Jobs: just updated"},
		{"exactly at the limit", history{}.worked(7*24*time.Hour, 100), "Jobs: updated 7 days ago"},
		{"works again after a failure", history{}.failed(5*time.Hour, "no internet").worked(time.Hour, 100), "Jobs: updated an hour ago"},
		{"half is still normal", history{}.worked(5*time.Hour, 100).worked(time.Hour, 50), "Jobs: updated an hour ago"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.runs.status(); got.Bad || got.Text != tt.want {
				t.Errorf("\n got %+v\nwant %q, not bad", got, tt.want)
			}
		})
	}
}

func TestReportWarns(t *testing.T) {
	tests := []struct {
		name string
		runs history
		want string
	}{
		{"never", nil, "Jobs: never"},
		{"too old", history{}.worked(8*24*time.Hour, 100), "Jobs: updated 8 days ago. This is too old"},
		{"failed after it worked", history{}.worked(5*time.Hour, 100).failed(time.Hour, "no internet"), "Jobs: updated 5 hours ago. The last try failed: no internet"},
		{"much less than before", history{}.worked(5*time.Hour, 100).worked(time.Hour, 49), "Jobs: updated an hour ago. It found only 49, and 100 the time before"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			want := tt.want + `. Click "Find new jobs"`
			if got := tt.runs.status(); !got.Bad || got.Text != want {
				t.Errorf("\n got %+v\nwant %q, and bad", got, want)
			}
		})
	}
}

func TestIsFresh(t *testing.T) {
	tests := []struct {
		name string
		runs history
		want bool
	}{
		{"never", nil, false},
		{"exactly at the limit", history{}.worked(12*time.Hour, 100), true},
		{"older", history{}.worked(13*time.Hour, 100), false},
		{"only a failure", history{}.failed(time.Hour, "no internet"), false},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := tt.runs.read().IsFresh(12*time.Hour, now); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
