package api

import (
	"net/http"
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/application"
)

// apiWithDuplicate gives the ids of an application, and of a duplicate of it that has one email.
func apiWithDuplicate(t *testing.T) (api *testAPI, original, duplicate string) {
	t.Helper()
	api = newAPI(t, waiting(), &application.Application{Company: "Example", Role: "Tester", Stage: application.ToApply})
	original, duplicate = api.stored(t)[0].ID, api.stored(t)[1].ID
	addEmail(t, api, duplicate)
	if answer := mark(api, duplicate, original); answer != http.StatusOK {
		t.Fatalf("got %d", answer)
	}
	return api, original, duplicate
}

func mark(api *testAPI, id, original string) int {
	return api.ask(http.MethodPut, "/api/applications/"+id+"/original", `{"original":"`+original+`"}`).Code
}

func TestADuplicateLeavesTheList(t *testing.T) {
	api, original, _ := apiWithDuplicate(t)
	got := decode[applicationList](t, api.ask(http.MethodGet, "/api/applications", "")).Applications
	if len(got) != 1 || got[0].ID != original || got[0].Duplicates != 1 {
		t.Errorf("got %+v", got)
	}
}

func TestTheOriginalShowsItsDuplicatesAndTheirEmails(t *testing.T) {
	api, original, duplicate := apiWithDuplicate(t)
	got := decode[applicationHistory](t, api.ask(http.MethodGet, "/api/applications/"+original, ""))
	if len(got.Duplicates) != 1 || got.Duplicates[0].ID != duplicate || len(got.Emails) != 1 || got.Application.Emails != 1 {
		t.Errorf("got %+v", got)
	}
}

func TestUndoPutsADuplicateBackWithItsEmails(t *testing.T) {
	api, _, duplicate := apiWithDuplicate(t)
	got := decode[applicationJSON](t, api.ask(http.MethodDelete, "/api/applications/"+duplicate+"/original", ""))
	if got.ID != duplicate || got.Stage != "to apply" || got.Emails != 1 {
		t.Errorf("got %+v", got)
	}
}

func TestMarkingIsRefused(t *testing.T) {
	api, original, duplicate := apiWithDuplicate(t)
	for name, tt := range map[string]struct {
		id, original string
		want         int
	}{
		"of itself":         {original, original, http.StatusConflict},
		"of its duplicate":  {original, duplicate, http.StatusConflict},
		"of an unknown one": {original, "none", http.StatusNotFound},
	} {
		t.Run(name, func(t *testing.T) {
			if got := mark(api, tt.id, tt.original); got != tt.want {
				t.Errorf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestMarkingInTheWrongForm(t *testing.T) {
	if got := newAPI(t).ask(http.MethodPut, "/api/applications/1/original", "no").Code; got != http.StatusBadRequest {
		t.Errorf("got %d", got)
	}
}

func TestUndoForAnUnknownApplication(t *testing.T) {
	if got := newAPI(t).ask(http.MethodDelete, "/api/applications/none/original", "").Code; got != http.StatusNotFound {
		t.Errorf("got %d", got)
	}
}
