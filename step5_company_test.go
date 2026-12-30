package main

import (
	"math/rand/v2"
	"testing"
)

func TestStep5PickCompany(t *testing.T) {
	companies := []CompanyJobs{
		{Sponsor{"None", "3"}, 0},
		{Sponsor{"Big", "1"}, 30},
		{Sponsor{"Small", "2"}, 10},
	}
	random := rand.New(rand.NewPCG(1, 2))
	count := map[string]int{}
	for range 10_000 {
		count[PickCompany(companies, random).Name]++
	}
	if count["None"] != 0 {
		t.Errorf("a company without jobs was picked %d times", count["None"])
	}
	// 30 out of 40 is 75%, so about 7,500 of 10,000
	if count["Big"] < 7_200 || count["Big"] > 7_800 {
		t.Errorf("Big was picked %d times, want about 7500", count["Big"])
	}
	if count["Big"]+count["Small"] != 10_000 {
		t.Errorf("unexpected picks: %v", count)
	}
}
