package mail

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

func FuzzReadUpdates(f *testing.F) {
	f.Add("Example Jobs", "jobs@example.com", "Your application for Data Engineer", "Thank you for applying.")
	f.Add("", "x@mail.example.co.uk", "", "Helaas gaan we niet verder met je sollicitatie als Developer (m/v).")
	f.Add("A - B / C", "@", "at .", "We regret to inform you. We invite you for an interview")
	f.Add("\xff", "a@.", "\x00", "the position of \xe9 engineer at")
	f.Fuzz(func(t *testing.T, name, address, subject, body string) {
		email := Email{FromName: name, FromAddress: address, Subject: subject, Body: body}
		for _, update := range ReadUpdates([]Email{email}) {
			checkHasResult(t, update)
			checkNoSpaces(t, update.Company)
			checkNoSpaces(t, update.Role)
			checkRoleIsInEmail(t, update.Role, email)
		}
	})
}

func checkHasResult(t *testing.T, update Update) {
	t.Helper()
	if update.Result == NoResult {
		t.Error("an email without a result is no update")
	}
}

func checkNoSpaces(t *testing.T, name string) {
	t.Helper()
	if strings.TrimSpace(name) != name {
		t.Errorf("spaces around %q", name)
	}
}

func checkRoleIsInEmail(t *testing.T, role string, email Email) {
	t.Helper()
	if !strings.Contains(email.Subject, role) && !strings.Contains(email.Body, role) {
		t.Errorf("the role %q is not in the email", role)
	}
}

func FuzzFetchMessage(f *testing.F) {
	f.Add(`{"internalDate": "1796725434000", "payload": {"mimeType": "text/plain", "body": {"data": "SGVsbG8="}}}`)
	f.Add(`{"internalDate": "1", "payload": {"parts": [{"mimeType": "text/html", "body": {"data": "PGI-SGk8L2I-"}}, {"parts": [{}]}]}}`)
	f.Add(`{"internalDate": "x", "payload": null}`)
	f.Fuzz(func(t *testing.T, answer string) {
		client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, answer) })}
		message, err := fetchMessage(context.Background(), client, "https://gmail.example", "id")
		if err == nil && (message.Email.ID != "id" || !json.Valid(message.Raw)) {
			t.Errorf("got %+v", message)
		}
	})
}
