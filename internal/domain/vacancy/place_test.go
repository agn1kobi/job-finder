package vacancy

import (
	"testing"
)

func TestFitting(t *testing.T) {
	jobs := []Job{
		{Role: "Backend Engineer", Location: "Amsterdam"},
		{Role: "Backend Engineer", Location: "Berlin"},
		{Role: "Account Manager Software", Location: "Amsterdam"},
		{Role: "Office Assistant", Location: "Amsterdam"},
		{Role: "IT Support Specialist", Location: "Utrecht, Netherlands"},
	}
	got := Fitting(jobs)
	if len(got) != 2 || got[0] != jobs[0] || got[1] != jobs[4] {
		t.Errorf("got %v", got)
	}
}
