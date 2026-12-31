package search

import (
	"net/http"
	"os"
	"slices"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/vacancy"
	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func registerWith(page []byte) Register {
	return Register{&http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "text/html")
		w.Write(page)
	})}}
}

func TestReadsTheRegister(t *testing.T) {
	page, err := os.ReadFile("testdata/register.html")
	if err != nil {
		t.Fatal(err)
	}
	got, err := registerWith(page).Sponsors()
	if err != nil {
		t.Fatal(err)
	}
	want := []vacancy.Sponsor{
		{Name: `"AAE" Advanced Automated Equipment B.V.`, KvK: "17037842"},
		{Name: "Jansen & Zoon B.V.", KvK: "08013836"},
		{Name: "073 Meeting Company B.V.", KvK: "61829420"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("\n got %v\nwant %v", got, want)
	}
}

func TestARegisterWithoutCompaniesIsAProblem(t *testing.T) {
	if got, err := registerWith([]byte("<html><body>Down</body></html>")).Sponsors(); err == nil {
		t.Errorf("got %v and no problem", got)
	}
}
