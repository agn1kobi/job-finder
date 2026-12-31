package search

import (
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/vacancy"
)

func TestReadsTheRegister(t *testing.T) {
	page, err := os.Open("testdata/register.html")
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()

	got, err := ParseRegister(page)
	if err != nil {
		t.Fatal(err)
	}
	want := []vacancy.Sponsor{
		{Name: `"AAE" Advanced Automated Equipment B.V.`, KvK: "17037842"},
		{Name: "Jansen & Zoon B.V.", KvK: "08013836"}, // keeps the 0, drops the spaces
		{Name: "073 Meeting Company B.V.", KvK: "61829420"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("\n got %v\nwant %v", got, want)
	}
}

func TestPageWithoutTable(t *testing.T) {
	got, err := ParseRegister(strings.NewReader("<html><body>Down</body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want no companies", got)
	}
}
