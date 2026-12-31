package applog

import (
	"context"
	"testing"

	"github.com/agn1kobi/job-finder/internal/board"
	"github.com/agn1kobi/job-finder/internal/testdb"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func storeWithCompanies(t *testing.T, names ...string) *Store {
	t.Helper()
	store := NewStore(testdb.New(t))
	for i, name := range names {
		testdb.AddCompany(t, store.pool, board.Board{Sponsor: vacancy.Sponsor{ID: testdb.ID(i + 1), Name: name, KvK: testdb.ID(i + 1)}})
	}
	return store
}

func apply(t *testing.T, store *Store, companies ...string) []*Application {
	t.Helper()
	err := store.Update(context.Background(), func(log *Log) error {
		for _, company := range companies {
			log.Applications = append(log.Applications, &Application{Company: company, Stage: Applied})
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

func TestAnApplicationGoesToTheCompanyYouChoseBefore(t *testing.T) {
	store := storeWithCompanies(t, "Example Nederland B.V.")
	first := &Application{Company: "Example", CompanyID: testdb.ID(1), Stage: Applied}
	err := store.Update(context.Background(), func(log *Log) error {
		log.Applications = append(log.Applications, first)
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	if got := apply(t, store, "Example")[1].CompanyID; got != testdb.ID(1) {
		t.Errorf("got %s", got)
	}
}
