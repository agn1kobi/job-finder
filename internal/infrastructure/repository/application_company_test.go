package repository

import (
	"context"
	"slices"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

func storeWithCompanies(t *testing.T, names ...string) *Applications {
	t.Helper()
	store := NewApplications(testdb.New(t))
	for i, name := range names {
		testdb.AddCompany(t, store.pool, company.Board{Sponsor: vacancy.Sponsor{ID: testdb.ID(i + 1), Name: name, KvK: testdb.ID(i + 1)}})
	}
	return store
}

func apply(t *testing.T, store *Applications, companies ...string) []*application.Application {
	t.Helper()
	err := store.Update(context.Background(), func(log *application.Log) error {
		for _, company := range companies {
			log.Applications = append(log.Applications, &application.Application{Company: company, Stage: application.Applied})
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return loadAll(t, store)
}

func TestAnApplicationIsLinkedToTheCompanyWithItsName(t *testing.T) {
	store := storeWithCompanies(t, "Example B.V.", "Example Bank N.V.")
	if got := apply(t, store, "example")[0].CompanyID; got != testdb.ID(1) {
		t.Errorf("got %s", got)
	}
}

func TestAnUnclearNameGetsItsOwnCompany(t *testing.T) {
	for name, companies := range map[string][]string{
		"nobody has it":     {"Example Bank N.V."},
		"two companies fit": {"Example B.V.", "Example N.V."},
	} {
		t.Run(name, func(t *testing.T) {
			store := storeWithCompanies(t, companies...)
			id := apply(t, store, "Example")[0].CompanyID
			var onRegister bool
			err := store.pool.QueryRow(context.Background(), "SELECT on_register FROM companies WHERE id = $1 AND name = 'Example'", id).Scan(&onRegister)
			if err != nil || onRegister {
				t.Errorf("on register: %v, %v", onRegister, err)
			}
		})
	}
}

func TestTwoApplicationsAtANewCompanyShareIt(t *testing.T) {
	apps := apply(t, storeWithCompanies(t), "Example", "Example")
	if apps[0].CompanyID != apps[1].CompanyID {
		t.Error("the company was added twice")
	}
}

func TestAnApplicationShowsTheNameOfItsCompany(t *testing.T) {
	if got := apply(t, storeWithCompanies(t, "Example B.V."), "example")[0].Company; got != "Example B.V." {
		t.Errorf("got %q", got)
	}
}

func TestTheNameInAnApplicationIsKept(t *testing.T) {
	store := storeWithCompanies(t, "Example B.V.")
	apply(t, store, "example", "example", "Example B.V.")
	if got := find(t, NewCompanies(store.pool)).OtherNames; !slices.Equal(got, []string{"example"}) {
		t.Errorf("got %q", got)
	}
}

func TestAnApplicationGoesToTheCompanyWithItsOtherName(t *testing.T) {
	store := storeWithCompanies(t, "Voorbeeld B.V.")
	if _, err := store.pool.Exec(ctx, "INSERT INTO company_names (company_id, name) VALUES ($1, 'Example')", testdb.ID(1)); err != nil {
		t.Fatal(err)
	}
	if got := apply(t, store, "example")[0].CompanyID; got != testdb.ID(1) {
		t.Errorf("got %s", got)
	}
}
