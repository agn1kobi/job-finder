package application

import (
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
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
		{"best role first, then newest", []vacancy.Job{oldBackend, newData, newBackend}, nil, 15,
			[]vacancy.Job{newBackend, oldBackend, newData}},
		{"stops at the limit", []vacancy.Job{oldBackend, newData, newBackend}, nil, 2,
			[]vacancy.Job{newBackend, oldBackend}},
		{"skips seen jobs before counting", []vacancy.Job{oldBackend, newData, newBackend},
			[]Entry{{Company: "C", Role: "Backend Developer"}}, 2, []vacancy.Job{oldBackend, newData}},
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

func TestPickNewExcludesJobsWithoutDate(t *testing.T) {
	jobs := []vacancy.Job{
		job("A", "Developer", 1),
		{Company: "Undated", Role: "Developer"},
		job("B", "Developer", 2),
	}

	now := time.Date(2026, 12, 2, 0, 0, 0, 0, time.UTC)

	got := PickNew(jobs, nil, 15, now)

	if len(got) != 2 {
		t.Fatalf("got %d jobs, want 2", len(got))
	}

	for _, job := range got {
		if job.PostedOn.IsZero() {
			t.Errorf("unexpected undated job: %v", job)
		}
	}
}

func TestPickJobsTakesTheSameJobOnce(t *testing.T) {
	linked := func(company, link string) vacancy.Job {
		return vacancy.Job{Company: company, Role: "Backend Developer", URL: link}
	}
	for _, tt := range []struct {
		name  string
		other vacancy.Job
		want  int
	}{
		{"a sister company with the same link", linked("Sister", "https://example.com/1"), 1},
		{"the same role in another place", linked("Example", "https://example.com/2"), 1},
		{"the same role at another company", linked("Other", "https://other.test/1"), 2},
		{"another company, both without a link", linked("Other", ""), 2},
	} {
		t.Run(tt.name, func(t *testing.T) {
			first := linked("Example", "https://example.com/1")
			if tt.other.URL == "" {
				first.URL = ""
			}
			if got := PickJobs([]vacancy.Job{first, tt.other}, nil, 15); len(got) != tt.want {
				t.Errorf("got %d jobs, want %d", len(got), tt.want)
			}
		})
	}
}

func TestPickJobsKeepsTheNewestOfTheSameJob(t *testing.T) {
	older, newer := job("Example", "Developer", 1), job("Example", "Developer", 20)
	if got := PickJobs([]vacancy.Job{older, newer}, nil, 15); !slices.Equal(got, []vacancy.Job{newer}) {
		t.Errorf("got %v", got)
	}
}

func TestPickJobsKnowsAnApplicationAtTheSisterCompany(t *testing.T) {
	log := []Entry{{Company: "Example", Role: "Developer", Link: "https://example.com/1"}}
	if got := PickJobs([]vacancy.Job{{Company: "Sister", Role: "Developer", URL: "https://example.com/1"}}, log, 15); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestPickJobsKnowsAnApplicationAtTheCompanyBehindTheAddress(t *testing.T) {
	log := []Entry{{Company: "Example", Role: "Developer"}}
	if got := PickJobs([]vacancy.Job{{Company: "Investor", Role: "Developer", URL: "https://examplebv.recruitee.com/o/developer"}}, log, 15); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestPickNewLeavesOutOlderJobsWhenThereIsARecentOne(t *testing.T) {
	older, newer := job("A", "Developer", 1), job("B", "Data Engineer", 2)
	now := older.PostedOn.Add(recentAge + time.Hour)
	if got := PickNew([]vacancy.Job{older, newer}, nil, 15, now); !slices.Equal(got, []vacancy.Job{newer}) {
		t.Errorf("got %v", got)
	}
}

func TestPickNewGivesOlderJobsWhenNoRecentOnesAreLeft(t *testing.T) {
	older := job("A", "Developer", 1)
	now := older.PostedOn.Add(oldestAge)
	if got := PickNew([]vacancy.Job{older}, nil, 15, now); !slices.Equal(got, []vacancy.Job{older}) {
		t.Errorf("got %v", got)
	}
}

func TestPickNewGivesOlderJobsWhenTheRecentOnesAreSeen(t *testing.T) {
	older, recent := job("A", "Developer", 1), job("B", "Developer", 2)
	now := older.PostedOn.Add(recentAge + time.Hour)
	got := PickNew([]vacancy.Job{older, recent}, []Entry{{Company: "B", Role: "Developer"}}, 15, now)
	if !slices.Equal(got, []vacancy.Job{older}) {
		t.Errorf("got %v", got)
	}
}

func TestPickNewLeavesOutVeryOldJobs(t *testing.T) {
	old := job("A", "Developer", 1)
	now := old.PostedOn.Add(oldestAge + time.Hour)
	if got := PickNew([]vacancy.Job{old}, nil, 15, now); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestPickNewSortsNewestFirst(t *testing.T) {
	oldest := job("A", "Developer", 1)
	newest := job("B", "Developer", 20)
	middle := job("C", "Developer", 10)

	now := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)

	got := PickNew([]vacancy.Job{oldest, newest, middle}, nil, 15, now)
	want := []vacancy.Job{newest, middle, oldest}

	if !slices.Equal(got, want) {
		t.Errorf("\ngot  %v\nwant %v", got, want)
	}
}

func TestPickNewRespectsLimitAfterSorting(t *testing.T) {
	jobs := []vacancy.Job{
		job("A", "Developer", 1),
		job("B", "Developer", 20),
		job("C", "Developer", 10),
	}

	now := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)

	got := PickNew(jobs, nil, 2, now)
	want := []vacancy.Job{jobs[1], jobs[2]}

	if !slices.Equal(got, want) {
		t.Errorf("\ngot  %v\nwant %v", got, want)
	}
}

func TestPickNewLeavesOutAJobThatIsOnlyNewToMe(t *testing.T) {
	now := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	if got := PickNew([]vacancy.Job{{Company: "A", Role: "Developer", FirstSeen: now}}, nil, 15, now); len(got) != 0 {
		t.Errorf("got %v", got)
	}
}

func TestPickNewPutsTheBestRoleOfTheSameDayFirst(t *testing.T) {
	data, backend := job("A", "Data Engineer", 20), job("B", "Backend Developer", 20)
	got := PickNew([]vacancy.Job{data, backend}, nil, 15, backend.PostedOn)
	if want := []vacancy.Job{backend, data}; !slices.Equal(got, want) {
		t.Errorf("\ngot  %v\nwant %v", got, want)
	}
}

func undated(company string, day int) vacancy.Job {
	return vacancy.Job{Company: company, Role: "Developer", FirstSeen: time.Date(2026, 12, day, 0, 0, 0, 0, time.UTC)}
}

func TestPickUndatedLeavesOutJobsWithADate(t *testing.T) {
	want := undated("A", 1)
	if got := PickUndated([]vacancy.Job{job("B", "Developer", 2), want}, nil, 15); !slices.Equal(got, []vacancy.Job{want}) {
		t.Errorf("got %v", got)
	}
}

func TestPickUndatedStartsWithWhatWasSeenLast(t *testing.T) {
	older, newer := undated("A", 1), undated("B", 2)
	if got := PickUndated([]vacancy.Job{older, newer}, nil, 15); !slices.Equal(got, []vacancy.Job{newer, older}) {
		t.Errorf("got %v", got)
	}
}

func TestPickUndatedStopsAtTheLimit(t *testing.T) {
	if got := PickUndated([]vacancy.Job{undated("A", 1), undated("B", 2)}, nil, 1); len(got) != 1 {
		t.Errorf("got %v", got)
	}
}
