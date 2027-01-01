package repository

import (
	"context"
	"errors"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

var ctx = context.Background()

func storeWithExample(t *testing.T) *Companies {
	t.Helper()
	store := NewCompanies(testdb.New(t))
	testdb.AddCompany(t, store.pool, company.Board{Sponsor: vacancy.Sponsor{ID: testdb.ID(1), Name: "Example"}, Kind: "page", Slug: "https://example.com/jobs"})
	return store
}

func find(t *testing.T, store *Companies) company.Company {
	t.Helper()
	found, err := store.Find(ctx, testdb.ID(1))
	if err != nil {
		t.Fatal(err)
	}
	return found
}

func TestFindACompanyWhosePageWasNeverRead(t *testing.T) {
	if got := find(t, storeWithExample(t)); got.Sponsor.Name != "Example" || !got.HasPage() || got.Read != nil {
		t.Errorf("got %+v", got)
	}
}

func TestFindTellsWhyAPageFailed(t *testing.T) {
	store := storeWithExample(t)
	_, err := store.pool.Exec(ctx, "INSERT INTO boards (company_id, last_jobs, failures, failing_since, problem) VALUES ($1, 3, 1, now(), 'no answer')", testdb.ID(1))
	if err != nil {
		t.Fatal(err)
	}
	if got := find(t, store).Read; got == nil || got.Problem != "no answer" || got.Jobs != 3 || got.Since() == nil {
		t.Errorf("got %+v", got)
	}
}

func TestFindRefuses(t *testing.T) {
	store := storeWithExample(t)
	for name, id := range map[string]string{"an unknown company": testdb.ID(9), "something that is no id": "no id"} {
		t.Run(name, func(t *testing.T) {
			if _, err := store.Find(ctx, id); !errors.Is(err, company.ErrNotFound) {
				t.Errorf("got %v", err)
			}
		})
	}
}
