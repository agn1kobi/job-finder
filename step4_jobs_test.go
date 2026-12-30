package main

import (
	"slices"
	"testing"
	"time"
)

func job(company, role string, day int) Job {
	return Job{Company: company, Role: role, PostedOn: time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)}
}

func TestStep4PickJobs(t *testing.T) {
	oldBackend := job("A", "Backend Developer", 1)
	newData := job("B", "Data Engineer", 20)
	newBackend := job("C", "Backend Developer", 20)
	seniorData := job("D", "Senior Data Engineer", 25)

	tests := []struct {
		name  string
		jobs  []Job
		log   []LogEntry
		limit int
		want  []Job
	}{
		{"newest first, then best role", []Job{oldBackend, newData, newBackend}, nil, 15,
			[]Job{newBackend, newData, oldBackend}},
		{"stops at the limit", []Job{oldBackend, newData, newBackend}, nil, 2,
			[]Job{newBackend, newData}},
		{"skips seen jobs before counting", []Job{oldBackend, newData, newBackend},
			[]LogEntry{{"C", "Backend Developer", "applied"}}, 2, []Job{newData, oldBackend}},
		{"skips a level that does not fit", []Job{seniorData, oldBackend}, nil, 15,
			[]Job{oldBackend}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := PickJobs(tt.jobs, tt.log, tt.limit); !slices.Equal(got, tt.want) {
				t.Errorf("\n got %v\nwant %v", got, tt.want)
			}
		})
	}
}
