package mail

import (
	"strings"
	"testing"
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
