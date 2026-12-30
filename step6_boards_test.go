package main

import (
	"io"
	"os"
	"slices"
	"testing"
	"time"
)

func TestStep6Boards(t *testing.T) {
	sponsor := Sponsor{"Example B.V.", "08013836"}
	day := func(d int) time.Time { return time.Date(2026, 12, d, 0, 0, 0, 0, time.UTC) }

	tests := []struct {
		name  string
		file  string
		parse func(io.Reader, Sponsor) ([]Job, error)
		want  []Job
	}{
		{"Greenhouse", "testdata/greenhouse.json", ParseGreenhouse, []Job{
			{Company: "Example B.V.", KvK: "08013836", Role: "Backend Engineer", Location: "Amsterdam",
				URL: "https://job-boards.greenhouse.io/example/jobs/1", PostedOn: day(5)},
			// 22:30 on the 10th, five hours behind UTC, is already the 11th in UTC
			{Company: "Example B.V.", KvK: "08013836", Role: "Data Engineer", Location: "Berlin",
				URL: "https://job-boards.greenhouse.io/example/jobs/2", PostedOn: day(11)},
		}},
		{"Recruitee", "testdata/recruitee.json", ParseRecruitee, []Job{
			{Company: "Example B.V.", KvK: "08013836", Role: "PLC Engineer", Location: "Drunen, Netherlands",
				URL: "https://example.recruitee.com/o/plc-engineer", PostedOn: day(18)},
		}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			file, err := os.Open(tt.file)
			if err != nil {
				t.Fatal(err)
			}
			defer file.Close()
			got, err := tt.parse(file, sponsor)
			if err != nil {
				t.Fatal(err)
			}
			same := func(a, b Job) bool {
				sameDay := a.PostedOn.Equal(b.PostedOn)
				a.PostedOn, b.PostedOn = time.Time{}, time.Time{}
				return a == b && sameDay
			}
			if !slices.EqualFunc(got, tt.want, same) {
				t.Errorf("\n got %v\nwant %v", got, tt.want)
			}
		})
	}
}
