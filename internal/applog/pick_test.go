package applog

import (
	"math/rand/v2"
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

func TestPickMixedLeavesRoomForJobsWithoutDate(t *testing.T) {
	var jobs []vacancy.Job
	for _, name := range []string{"A", "B", "C", "D"} {
		jobs = append(jobs, vacancy.Job{Company: "Dated" + name, Role: "Developer", PostedOn: time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)})
		jobs = append(jobs, vacancy.Job{Company: "Undated" + name, Role: "Developer"})
	}
	count := func(picked []vacancy.Job) (undated int) {
		for _, job := range picked {
			if job.PostedOn.IsZero() {
				undated++
			}
		}
		return undated
	}
	if got := PickMixed(jobs, nil, 3); len(got) != 3 || count(got) != 1 {
		t.Errorf("limit 3: %v", got)
	}
	if got := PickMixed(jobs, nil, 7); len(got) != 7 || count(got) != 3 {
		t.Errorf("limit 7: %v", got)
	}
	if got := PickMixed(jobs, nil, 100); len(got) != 8 {
		t.Errorf("limit 100: %v", got)
	}
}

func TestPickCompany(t *testing.T) {
	companies := []CompanyJobs{
		{vacancy.Sponsor{Name: "None", KvK: "3"}, 0},
		{vacancy.Sponsor{Name: "Big", KvK: "1"}, 30},
		{vacancy.Sponsor{Name: "Small", KvK: "2"}, 10},
	}
	random := rand.New(rand.NewPCG(1, 2))
	count := map[string]int{}
	for range 10_000 {
		count[PickCompany(companies, random).Name]++
	}
	if count["None"] != 0 {
		t.Errorf("a company without jobs was picked %d times", count["None"])
	}
	// 30 out of 40 is 75%, so about 7,500 of 10,000
	if count["Big"] < 7_200 || count["Big"] > 7_800 {
		t.Errorf("Big was picked %d times, want about 7500", count["Big"])
	}
	if count["Big"]+count["Small"] != 10_000 {
		t.Errorf("unexpected picks: %v", count)
	}
}
