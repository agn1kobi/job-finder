package search

import (
	"context"
	"errors"
	"net/http"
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

func TestAJobSiteGetsOneRequestAtATime(t *testing.T) {
	busy := polite{sites: map[string]chan struct{}{"recruitee.com": make(chan struct{}, 1)}}
	busy.sites["recruitee.com"] <- struct{}{}
	stopped, stop := context.WithCancel(t.Context())
	stop()
	request, _ := http.NewRequestWithContext(stopped, http.MethodGet, "https://voorbeeld.recruitee.com", nil)
	if _, err := (&http.Client{Transport: busy}).Do(request); !errors.Is(err, context.Canceled) { //nolint:bodyclose // there is no answer
		t.Errorf("got %v", err)
	}
}

func TestAnotherWebsiteDoesNotWait(t *testing.T) {
	client := &http.Client{Transport: oneAtATime(fakeweb.Sites{"voorbeeld.nl": "hello"})}
	if firstPage(client, "https://voorbeeld.nl") == nil {
		t.Error("got no page")
	}
}
