package applog

import (
	"fmt"
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func job(company, role string, day int) vacancy.Job {
	return vacancy.Job{Company: company, Role: role, PostedOn: time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)}
}

func TestPickJobs(t *testing.T) {
	oldBackend := job("A", "Backend Developer", 1)
	newData := job("B", "Data Engineer", 20)
	newBackend := job("C", "Backend Developer", 20)
	seniorData := job("D", "Senior Data Engineer", 25)

	tests := []struct {
		name  string
		jobs  []vacancy.Job
		log   []Entry
		limit int
		want  []vacancy.Job
	}{
		{"newest first, then best role", []vacancy.Job{oldBackend, newData, newBackend}, nil, 15,
			[]vacancy.Job{newBackend, newData, oldBackend}},
		{"stops at the limit", []vacancy.Job{oldBackend, newData, newBackend}, nil, 2,
			[]vacancy.Job{newBackend, newData}},
		{"skips seen jobs before counting", []vacancy.Job{oldBackend, newData, newBackend},
			[]Entry{{"C", "Backend Developer", "applied"}}, 2, []vacancy.Job{newData, oldBackend}},
		{"skips a level that does not fit", []vacancy.Job{seniorData, oldBackend}, nil, 15,
			[]vacancy.Job{oldBackend}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PickJobs(tt.jobs, tt.log, tt.limit); !slices.Equal(got, tt.want) {
				t.Errorf("\n got %v\nwant %v", got, tt.want)
			}
		})
	}
}

func countUndated(jobs []vacancy.Job) (undated int) {
	for _, job := range jobs {
		if job.PostedOn.IsZero() {
			undated++
		}
	}
	return undated
}

func TestPickMixedLeavesRoomForJobsWithoutDate(t *testing.T) {
	var jobs []vacancy.Job
	for _, name := range []string{"A", "B", "C", "D"} {
		jobs = append(jobs, job("Dated"+name, "Developer", 1), vacancy.Job{Company: "Undated" + name, Role: "Developer"})
	}
	for _, tt := range []struct{ limit, dated, undated int }{{3, 2, 1}, {7, 4, 3}, {100, 4, 4}} {
		t.Run(fmt.Sprintf("limit %d", tt.limit), func(t *testing.T) {
			got := PickMixed(jobs, nil, tt.limit)
			if undated := countUndated(got); undated != tt.undated || len(got)-undated != tt.dated {
				t.Errorf("got %d with a date and %d without, want %d and %d", len(got)-undated, undated, tt.dated, tt.undated)
			}
		})
	}
}
