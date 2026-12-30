package main

import (
	"os"
	"slices"
	"strings"
	"testing"
)

func TestStep1ReadsTheRegister(t *testing.T) {
	page, err := os.Open("testdata/register.html")
	if err != nil {
		t.Fatal(err)
	}
	defer page.Close()

	got, err := ParseRegister(page)
	if err != nil {
		t.Fatal(err)
	}
	want := []Sponsor{
		{`"AAE" Advanced Automated Equipment B.V.`, "17037842"},
		{"Jansen & Zoon B.V.", "08013836"}, // keeps the 0, drops the spaces
		{"073 Meeting Company B.V.", "61829420"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("\n got %v\nwant %v", got, want)
	}
}

func TestStep1PageWithoutTable(t *testing.T) {
	got, err := ParseRegister(strings.NewReader("<html><body>Down</body></html>"))
	if err != nil {
		t.Fatal(err)
	}
	if len(got) != 0 {
		t.Errorf("got %v, want no companies", got)
	}
}
