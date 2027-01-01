package search

import (
	"testing"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func TestFindsTheCompanyOnAJobSiteByName(t *testing.T) {
	got := boardWith(fakeweb.Sites{"voorbeeldlabs.bamboohr.com/careers/list": `{"result": [{"id": "1", "jobOpeningName": "Chef", "location": {"city": "Delft, Netherlands"}}]}`})
	if got != "voorbeeldlabs" {
		t.Errorf("got %q", got)
	}
}

func TestACompanyAbroadWithTheSameNameOnAJobSite(t *testing.T) {
	got := boardWith(fakeweb.Sites{"voorbeeldlabs.bamboohr.com/careers/list": `{"result": [{"id": "1", "jobOpeningName": "Chef", "location": {"city": "Lima"}}]}`})
	if got != "" {
		t.Errorf("got %q", got)
	}
}
