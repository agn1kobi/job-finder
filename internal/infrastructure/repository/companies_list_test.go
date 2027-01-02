package repository

import (
	"slices"
	"testing"
	"time"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

// storeWithThree has Alpha, Beta with an application and another name, and Gamma with a broken jobs page.
func storeWithThree(t *testing.T) *Companies {
	t.Helper()
	store := NewCompanies(testdb.New(t))
	for _, sql := range []string{
		"INSERT INTO companies (id, name, kvk) VALUES ($1, 'Alpha 100%', '1'), ($2, 'Beta', '2'), ($3, 'Gamma', '3')",
		"INSERT INTO applications (company_id, role, note) SELECT $2, 'Tester', '' WHERE $1 <> $3::uuid",
		"INSERT INTO company_names (company_id, name) SELECT $2, 'Bakery' WHERE $1 <> $3::uuid",
		"INSERT INTO boards (company_id, last_jobs, empty_since, broken) SELECT $3, 4, now(), true WHERE $1 <> $2::uuid",
	} {
		if _, err := store.pool.Exec(ctx, sql, testdb.ID(1), testdb.ID(2), testdb.ID(3)); err != nil {
			t.Fatal(err)
		}
	}
	return store
}

func namesOf(t *testing.T, store *Companies, group company.Group, search string, from, limit int) (names []string) {
	t.Helper()
	found, err := store.List(ctx, group, search, from, limit)
	if err != nil {
		t.Fatal(err)
	}
	for _, one := range found {
		names = append(names, one.Sponsor.Name)
	}
	return names
}

func TestListCompanies(t *testing.T) {
	store := storeWithThree(t)
	for _, tt := range []struct {
		name        string
		group       company.Group
		search      string
		from, limit int
		want        []string
	}{
		{"mine first, then by name", company.All, "", 0, 9, []string{"Beta", "Alpha 100%", "Gamma"}},
		{"only mine", company.Mine, "", 0, 9, []string{"Beta"}},
		{"only broken jobs pages", company.Broken, "", 0, 9, []string{"Gamma"}},
		{"by a part of the name", company.All, "AMM", 0, 9, []string{"Gamma"}},
		{"by another name", company.All, "bakery", 0, 9, []string{"Beta"}},
		{"a percent sign is just a sign", company.All, "0%", 0, 9, []string{"Alpha 100%"}},
		{"the next part", company.All, "", 1, 1, []string{"Alpha 100%"}},
		{"an unknown group", "other", "", 0, 9, nil},
	} {
		t.Run(tt.name, func(t *testing.T) {
			if got := namesOf(t, store, tt.group, tt.search, tt.from, tt.limit); !slices.Equal(got, tt.want) {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func storeWithRefusal(t *testing.T) *Companies {
	t.Helper()
	store := storeWithThree(t)
	if _, err := store.pool.Exec(ctx, "UPDATE boards SET refused = true"); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestACompanyThatRefusesComesFirst(t *testing.T) {
	if got := namesOf(t, storeWithRefusal(t), company.All, "", 0, 9); !slices.Equal(got, []string{"Gamma", "Beta", "Alpha 100%"}) {
		t.Errorf("got %q", got)
	}
}

func TestACompanyThatRefusesIsNotFirstAfterALook(t *testing.T) {
	store := storeWithRefusal(t)
	now := time.Now()
	if err := store.SaveLookedAt(ctx, testdb.ID(3), &now); err != nil {
		t.Fatal(err)
	}
	if got := namesOf(t, store, company.All, "", 0, 9); !slices.Equal(got, []string{"Beta", "Alpha 100%", "Gamma"}) {
		t.Errorf("got %q", got)
	}
}

func TestCountCompaniesThatRefuse(t *testing.T) {
	if got, err := storeWithRefusal(t).Count(ctx, ""); err != nil || got.Refused != 1 {
		t.Errorf("got %+v and %v", got, err)
	}
}

func TestACompanyWithANoteIsMine(t *testing.T) {
	store := storeWithThree(t)
	if _, err := store.pool.Exec(ctx, "UPDATE companies SET note = 'needs Dutch' WHERE name = 'Gamma'"); err != nil {
		t.Fatal(err)
	}
	if got := namesOf(t, store, company.Mine, "", 0, 9); !slices.Equal(got, []string{"Beta", "Gamma"}) {
		t.Errorf("got %q", got)
	}
}

func TestCountCompanies(t *testing.T) {
	store := storeWithThree(t)
	for search, want := range map[string]company.Counts{"": {All: 3, Mine: 1, Broken: 1}, "beta": {All: 1, Mine: 1}} {
		t.Run("search "+search, func(t *testing.T) {
			if got, err := store.Count(ctx, search); err != nil || got != want {
				t.Errorf("got %+v and %v, want %+v", got, err, want)
			}
		})
	}
}
