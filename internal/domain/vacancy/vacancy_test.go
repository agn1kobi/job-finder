package vacancy

import (
	"testing"
	"time"
)

func TestNewSince(t *testing.T) {
	first := time.Date(2026, 12, 1, 9, 0, 0, 0, time.UTC)
	later, posted := first.Add(48*time.Hour), first.Add(-240*time.Hour)
	for name, tt := range map[string]struct {
		job  Job
		want time.Time
	}{
		"the website says it":             {Job{PostedOn: posted, FirstSeen: later, CompanyFirstSeen: first}, posted},
		"it came after the other jobs":    {Job{FirstSeen: later, CompanyFirstSeen: first}, later},
		"it was there from the beginning": {Job{FirstSeen: first, CompanyFirstSeen: first}, time.Time{}},
	} {
		t.Run(name, func(t *testing.T) {
			if got := tt.job.NewSince(); !got.Equal(tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}
