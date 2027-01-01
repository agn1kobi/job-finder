package application

import "testing"

func TestAlmostSameTitle(t *testing.T) {
	for _, tt := range []struct {
		name, a, b string
		want       bool
	}{
		{"another level and word for the work", "Senior Backend Developer", "Backend Engineer", true},
		{"more words", "Backend Developer Payments", "Backend Developer", true},
		{"only common words", "Software Engineer", "Senior Software Developer", true},
		{"one with only common words", "Software Engineer", "Backend Engineer", false},
		{"other work", "Backend Developer", "Data Engineer", false},
		{"no title", "", "Software Engineer", false},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := almostSameTitle(tt.a, tt.b); got != tt.want {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

func logAtOneCompany(others ...*Application) (*Log, *Application) {
	suggestion := &Application{ID: "new", CompanyID: "1", Role: "Backend Developer", Stage: ToApply}
	return &Log{Applications: append(others, suggestion)}, suggestion
}

func TestLooksLikePrefersWhatYouDidSomethingWith(t *testing.T) {
	log, suggestion := logAtOneCompany(
		&Application{ID: "a", CompanyID: "1", Role: "Backend Engineer", Stage: ToApply},
		&Application{ID: "b", CompanyID: "1", Role: "Senior Backend Engineer", Stage: Rejected})
	if got := log.LooksLike(suggestion); got == nil || got.ID != "b" {
		t.Errorf("got %+v", got)
	}
}

func TestLooksLikeIsOnlyForTheSameCompany(t *testing.T) {
	log, suggestion := logAtOneCompany(&Application{ID: "a", CompanyID: "2", Role: "Backend Engineer", Stage: Applied})
	if got := log.LooksLike(suggestion); got != nil {
		t.Errorf("got %+v", got)
	}
}

func TestOthersAtLeavesOutDuplicates(t *testing.T) {
	log, suggestion := logAtOneCompany(
		&Application{ID: "a", CompanyID: "1", Stage: Applied},
		&Application{ID: "b", CompanyID: "1", Stage: Applied, OriginalID: "a"})
	if got := log.OthersAt(suggestion); len(got) != 1 || got[0].ID != "a" {
		t.Errorf("got %+v", got)
	}
}
