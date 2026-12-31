package jobsite

import (
	"io"
	"os"
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
)

var example = vacancy.Sponsor{Name: "Example B.V.", KvK: "08013836"}

func parseFile(t *testing.T, name string, parse func(io.Reader, vacancy.Sponsor) ([]vacancy.Job, error)) []vacancy.Job {
	t.Helper()
	file, err := os.Open(name)
	if err != nil {
		t.Fatal(err)
	}
	defer file.Close()
	jobs, err := parse(file, example)
	if err != nil {
		t.Fatal(err)
	}
	return jobs
}

func compareJobs(t *testing.T, got, want []vacancy.Job) {
	t.Helper()
	same := func(a, b vacancy.Job) bool {
		sameDay := a.PostedOn.Equal(b.PostedOn)
		a.PostedOn, b.PostedOn = time.Time{}, time.Time{}
		return a == b && sameDay
	}
	if !slices.EqualFunc(got, want, same) {
		t.Errorf("\n got %v\nwant %v", got, want)
	}
}

func december(day int) time.Time { return time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC) }

func TestParseGreenhouse(t *testing.T) {
	compareJobs(t, parseFile(t, "testdata/greenhouse.json", ParseGreenhouse), []vacancy.Job{
		{Company: "Example B.V.", KvK: "08013836", Role: "Backend Engineer", Location: "Amsterdam",
			URL: "https://job-boards.greenhouse.io/example/jobs/1", PostedOn: december(5)},
		{Company: "Example B.V.", KvK: "08013836", Role: "Data Engineer", Location: "Berlin",
			URL: "https://job-boards.greenhouse.io/example/jobs/2", PostedOn: december(11)},
	})
}

func TestParseRecruitee(t *testing.T) {
	compareJobs(t, parseFile(t, "testdata/recruitee.json", ParseRecruitee), []vacancy.Job{
		{Company: "Example B.V.", KvK: "08013836", Role: "PLC Engineer", Location: "Drunen, Netherlands",
			URL: "https://example.recruitee.com/o/plc-engineer", PostedOn: december(18)},
	})
}
