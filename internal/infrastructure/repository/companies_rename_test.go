package repository

import (
	"slices"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/company"
	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/testdb"
)

// storeWithRegister saves one register after the other. The first company in it has id 1.
func storeWithRegister(t *testing.T, registers ...[]vacancy.Sponsor) *Companies {
	t.Helper()
	store := NewCompanies(testdb.New(t))
	first := registers[0][0]
	first.ID = testdb.ID(1)
	testdb.AddCompany(t, store.pool, company.Board{Sponsor: first})
	for _, register := range registers {
		if err := store.SaveRegister(ctx, register); err != nil {
			t.Fatal(err)
		}
	}
	return store
}

func countCompanies(t *testing.T, store *Companies) (count int) {
	t.Helper()
	if err := store.pool.QueryRow(ctx, "SELECT count(*) FROM companies").Scan(&count); err != nil {
		t.Fatal(err)
	}
	return count
}

func renamedStore(t *testing.T) *Companies {
	t.Helper()
	return storeWithRegister(t, []vacancy.Sponsor{{Name: "Example B.V.", KvK: "1"}}, []vacancy.Sponsor{{Name: "Voorbeeld B.V.", KvK: "1"}})
}

func TestARenamedCompanyKeepsItsRow(t *testing.T) {
	store := renamedStore(t)
	if got := find(t, store); got.Sponsor.Name != "Voorbeeld B.V." || !got.OnRegister || countCompanies(t, store) != 1 {
		t.Errorf("got %+v, and %d companies", got, countCompanies(t, store))
	}
}

func TestARenamedCompanyKeepsItsOldName(t *testing.T) {
	if got := find(t, renamedStore(t)).OtherNames; !slices.Equal(got, []string{"Example B.V."}) {
		t.Errorf("got %q", got)
	}
}

func TestACompanyThatGetsItsOldNameBack(t *testing.T) {
	old, changed := []vacancy.Sponsor{{Name: "Example B.V.", KvK: "1"}}, []vacancy.Sponsor{{Name: "Voorbeeld B.V.", KvK: "1"}}
	if got := find(t, storeWithRegister(t, old, changed, old)); got.Sponsor.Name != "Example B.V." || !slices.Equal(got.OtherNames, []string{"Voorbeeld B.V."}) {
		t.Errorf("got %+v", got)
	}
}

func TestCompaniesThatShareANumberStayApart(t *testing.T) {
	one := []vacancy.Sponsor{{Name: "Example Bureau", KvK: "1"}}
	store := storeWithRegister(t, one, append(one, vacancy.Sponsor{Name: "Example Ministry", KvK: "1"}))
	if got := countCompanies(t, store); got != 2 {
		t.Errorf("got %d companies, want 2", got)
	}
}

func TestCompaniesWithoutANumberAreNotRenamed(t *testing.T) {
	store := storeWithRegister(t, []vacancy.Sponsor{{Name: "Example"}}, []vacancy.Sponsor{{Name: "Voorbeeld"}})
	if got := countCompanies(t, store); got != 2 {
		t.Errorf("got %d companies, want 2", got)
	}
}
