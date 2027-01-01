package api

import (
	"errors"
	"net/http"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/application"
)

func apiWithJob(t *testing.T, link string) (api *testAPI, path string) {
	t.Helper()
	api = newAPI(t, &application.Application{Company: "Example", Role: "Tester", Stage: application.ToApply, Note: link})
	return api, "/api/applications/" + api.stored(t)[0].ID
}

func TestTheLetterKnowsItsJob(t *testing.T) {
	api, path := apiWithJob(t, "https://example.com/1")
	got := decode[letterJSON](t, api.ask(http.MethodGet, path+"/letter", ""))
	if got.Company != "Example" || got.Role != "Tester" || got.Link != "https://example.com/1" || !strings.Contains(got.Instructions, "Tester at Example") {
		t.Errorf("got %+v", got)
	}
}

func TestTheTextOfAJob(t *testing.T) {
	api, path := apiWithJob(t, "https://example.com/1")
	if got := decode[jobText](t, api.ask(http.MethodGet, path+"/job", "")); got.Text != "The job at https://example.com/1" {
		t.Errorf("got %+v", got)
	}
}

func TestAJobThatCannotBeRead(t *testing.T) {
	api, path := apiWithJob(t, "https://example.com/1")
	api.outside.err = errors.New("403")
	wantProblem(t, api.ask(http.MethodGet, path+"/job", ""), http.StatusConflict, "paste its text")
}

func TestAJobWithoutALink(t *testing.T) {
	api, path := apiWithJob(t, "")
	wantProblem(t, api.ask(http.MethodGet, path+"/job", ""), http.StatusConflict, "has no link")
}

func TestTheLetterOfAnUnknownApplication(t *testing.T) {
	api := newAPI(t)
	for _, part := range []string{"letter", "job"} {
		t.Run(part, func(t *testing.T) {
			wantProblem(t, api.ask(http.MethodGet, "/api/applications/none/"+part, ""), http.StatusNotFound, "does not exist")
		})
	}
}
