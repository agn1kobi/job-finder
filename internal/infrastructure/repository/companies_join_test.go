package repository

import (
	"errors"
	"slices"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

// storeToJoin has 1: Example on the register, 2: the same one outside it with an application, 3: outside it with a job.
func storeToJoin(t *testing.T) *Companies {
	t.Helper()
	store := NewCompanies(testdb.New(t))
	for _, sql := range []string{
		`INSERT INTO companies (id, name, kvk, on_register, note) VALUES ('` + testdb.ID(1) + `', 'Example Nederland B.V.', '1', true, 'big'),
			('` + testdb.ID(2) + `', 'Example', '', false, 'friendly'), ('` + testdb.ID(3) + `', 'Left', '3', false, '')`,
		`INSERT INTO jobs (company_id, role, url, location) VALUES ('` + testdb.ID(3) + `', 'Tester', '', '')`,
		`INSERT INTO applications (company_id, role, note) VALUES ('` + testdb.ID(2) + `', 'Tester', '')`,
	} {
		if _, err := store.pool.Exec(ctx, sql); err != nil {
			t.Fatal(err)
		}
	}
	return store
}

func joined(t *testing.T) *Companies {
	t.Helper()
	store := storeToJoin(t)
	if err := store.Join(ctx, testdb.ID(2), testdb.ID(1)); err != nil {
		t.Fatal(err)
	}
	return store
}

func TestSimilarFindsTheLongerName(t *testing.T) {
	got, err := storeToJoin(t).Similar(ctx, "Example")
	if err != nil || len(got) != 1 || got[0].ID != testdb.ID(1) {
		t.Errorf("got %+v and %v", got, err)
	}
}

func TestJoinMovesTheApplications(t *testing.T) {
	var company string
	err := joined(t).pool.QueryRow(ctx, "SELECT company_id FROM applications").Scan(&company)
	if err != nil || company != testdb.ID(1) {
		t.Errorf("got %s and %v", company, err)
	}
}

func TestJoinKeepsBothNotes(t *testing.T) {
	if got := find(t, joined(t)).Note; got != "big; friendly" {
		t.Errorf("got %q", got)
	}
}

func TestJoinKeepsTheOldName(t *testing.T) {
	if got := find(t, joined(t)).OtherNames; !slices.Equal(got, []string{"Example"}) {
		t.Errorf("got %q", got)
	}
}

func TestJoinKeepsTheOtherNamesOfTheOldCompany(t *testing.T) {
	store := storeToJoin(t)
	if _, err := store.pool.Exec(ctx, "INSERT INTO company_names (company_id, name) VALUES ($1, 'Voorbeeld')", testdb.ID(2)); err != nil {
		t.Fatal(err)
	}
	if err := store.Join(ctx, testdb.ID(2), testdb.ID(1)); err != nil {
		t.Fatal(err)
	}
	if got := find(t, store).OtherNames; !slices.Contains(got, "Voorbeeld") {
		t.Errorf("got %q", got)
	}
}

func TestJoinRemovesTheOtherCompany(t *testing.T) {
	if _, err := joined(t).Find(ctx, testdb.ID(2)); !errors.Is(err, company.ErrNotFound) {
		t.Errorf("got %v", err)
	}
}

func TestJoinRefuses(t *testing.T) {
	store := storeToJoin(t)
	for name, ids := range map[string][2]string{
		"a company on the register":       {testdb.ID(1), testdb.ID(1)},
		"a company with jobs":             {testdb.ID(3), testdb.ID(1)},
		"one that is not on the register": {testdb.ID(2), testdb.ID(3)},
		"something that is no id":         {"no id", testdb.ID(1)},
	} {
		t.Run(name, func(t *testing.T) {
			if err := store.Join(ctx, ids[0], ids[1]); !errors.Is(err, company.ErrCannotJoin) {
				t.Errorf("got %v", err)
			}
		})
	}
}
