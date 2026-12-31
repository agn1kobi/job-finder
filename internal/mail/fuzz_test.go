package mail

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"testing"

	"github.com/agn1kobi/job-finder/internal/fakeweb"
)

// Anybody can send you an email, so reading one must never crash, whatever is
// in it. To search for new problems: go test -fuzz FuzzReadUpdates ./internal/mail
func FuzzReadUpdates(f *testing.F) {
	f.Add("Example Jobs", "jobs@example.com", "Your application for Data Engineer", "Thank you for applying.")
	f.Add("", "x@mail.example.co.uk", "", "Helaas gaan we niet verder met je sollicitatie als Developer (m/v).")
	f.Add("A - B / C", "@", "at .", "We regret to inform you. We invite you for an interview")
	f.Add("\xff", "a@.", "\x00", "the position of \xe9 engineer at")
	f.Fuzz(func(t *testing.T, name, address, subject, body string) {
		updates := ReadUpdates([]Email{{FromName: name, FromAddress: address, Subject: subject, Body: body}})
		for _, update := range updates {
			if update.Result == NoResult {
				t.Error("an email without a result is no update")
			}
			if strings.TrimSpace(update.Role) != update.Role || strings.TrimSpace(update.Company) != update.Company {
				t.Errorf("spaces around %q or %q", update.Company, update.Role)
			}
			if update.Role != "" && !strings.Contains(subject, update.Role) && !strings.Contains(body, update.Role) {
				t.Errorf("the role %q is not in the email", update.Role)
			}
		}
	})
}

// The answer of Gmail, with parts inside parts.
func FuzzFetchMessage(f *testing.F) {
	f.Add(`{"internalDate": "1796725434000", "payload": {"mimeType": "text/plain", "body": {"data": "SGVsbG8="}}}`)
	f.Add(`{"internalDate": "1", "payload": {"parts": [{"mimeType": "text/html", "body": {"data": "PGI-SGk8L2I-"}}, {"parts": [{}]}]}}`)
	f.Add(`{"internalDate": "x", "payload": null}`)
	f.Fuzz(func(t *testing.T, answer string) {
		client := &http.Client{Transport: fakeweb.Func(func(w http.ResponseWriter, _ *http.Request) { fmt.Fprint(w, answer) })}
		message, err := fetchMessage(client, "https://gmail.example", "id")
		if err == nil && (message.Email.ID != "id" || !json.Valid(message.Raw)) {
			t.Errorf("got %+v", message)
		}
	})
}
