package api

import (
	"errors"
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/application"
)

func apiWithJob(t *testing.T) (api *testAPI, path string) {
	t.Helper()
	api = newAPI(t, &application.Application{Company: "Example", Role: "Tester", Stage: application.ToApply, Note: "https://example.com/1"})
	return api, "/api/applications/" + api.stored(t)[0].ID + "/letter"
}

func TestAnApplicationStartsWithoutALetter(t *testing.T) {
	api, path := apiWithJob(t)
	got := decode[letterJSON](t, api.ask(http.MethodGet, path, ""))
	if want := (letterJSON{Company: "Example", Role: "Tester", Link: "https://example.com/1"}); got != want {
		t.Errorf("got %+v, want %+v", got, want)
	}
}

func TestALetterIsSaved(t *testing.T) {
	api, path := apiWithJob(t)
	decode[letterJSON](t, api.ask(http.MethodPut, path, `{"job":"You test.","text":"Dear Example"}`))
	got := decode[letterJSON](t, api.ask(http.MethodGet, path, ""))
	if got.Job != "You test." || got.Text != "Dear Example" || got.Question == "" {
		t.Errorf("got %+v", got)
	}
}

func TestReadingTheJobKeepsTheLetter(t *testing.T) {
	api, path := apiWithJob(t)
	decode[letterJSON](t, api.ask(http.MethodPut, path, `{"job":"","text":"Dear Example"}`))
	got := decode[letterJSON](t, api.ask(http.MethodPost, path+"/job", ""))
	if got.Job != "The job at https://example.com/1" || got.Text != "Dear Example" {
		t.Errorf("got %+v", got)
	}
}

func TestAJobThatCannotBeRead(t *testing.T) {
	api, path := apiWithJob(t)
	api.outside.err = errors.New("403")
	wantProblem(t, api.ask(http.MethodPost, path+"/job", ""), http.StatusConflict, "paste its text")
}

func TestAJobWithoutALink(t *testing.T) {
	api := newAPI(t, &application.Application{Company: "Example", Stage: application.ToApply})
	answer := api.ask(http.MethodPost, "/api/applications/"+api.stored(t)[0].ID+"/letter/job", "")
	wantProblem(t, answer, http.StatusConflict, "has no link")
}

func TestTheLetterOfAnUnknownApplication(t *testing.T) {
	api := newAPI(t)
	for _, ask := range [][3]string{{http.MethodGet, "", ""}, {http.MethodPut, "", `{"job":"","text":""}`}, {http.MethodPost, "/job", ""}} {
		t.Run(ask[0], func(t *testing.T) {
			wantProblem(t, api.ask(ask[0], "/api/applications/none/letter"+ask[1], ask[2]), http.StatusNotFound, "does not exist")
		})
	}
}

func TestALetterInTheWrongForm(t *testing.T) {
	api, path := apiWithJob(t)
	wantProblem(t, api.ask(http.MethodPut, path, "no json"), http.StatusBadRequest, "not in the right form")
}
