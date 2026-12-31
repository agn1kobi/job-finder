package mail

import (
	"encoding/base64"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

// All companies and emails here are made up.
func TestReadUpdates(t *testing.T) {
	tests := []struct {
		name  string
		email Email
		want  Update
	}{
		{"confirmation", Email{FromAddress: "jobs@voorbeeld.nl", Subject: "Your application",
			Body: "Hi, thank you for applying for the Backend Engineer position at Voorbeeld. We will be in touch."},
			Update{Company: "voorbeeld", Role: "Backend Engineer", Result: Waiting}},
		{"a rejection that also says thank you", Email{FromAddress: "jobs@voorbeeld.nl", Subject: "Update",
			Body: "Thank you for applying for the role of Data Engineer at Voorbeeld. Unfortunately, we will not be moving forward with your application."},
			Update{Company: "voorbeeld", Role: "Data Engineer", Result: Rejected}},
		{"Dutch confirmation", Email{FromAddress: "werken@voorbeeld.nl", Subject: "Bedankt voor je sollicitatie",
			Body: "Leuk dat je hebt gesolliciteerd op de functie van Software Developer bij Voorbeeld."},
			Update{Company: "voorbeeld", Role: "Software Developer", Result: Waiting}},
		{"Dutch rejection", Email{FromAddress: "werken@voorbeeld.nl", Subject: "Je sollicitatie",
			Body: "Bedankt voor je sollicitatie op de functie van PLC Engineer. We hebben besloten om door te gaan met andere kandidaten."},
			Update{Company: "voorbeeld", Role: "PLC Engineer", Result: Rejected}},
		{"company from the text when a mail service sends it", Email{FromName: "Hiring Team", FromAddress: "no-reply@ashbyhq.com",
			Subject: "Thanks for applying to Fictief Labs!", Body: "We received your application."},
			Update{Company: "Fictief Labs", Result: Waiting}},
		{"company from the sender as a last resort", Email{FromName: "Fictief Recruitment Team", FromAddress: "x@recruitee-mail.com",
			Subject: "Hello", Body: "We have received your application."},
			Update{Company: "Fictief", Result: Waiting}},
		{"Dutch careers address", Email{FromAddress: "no-reply@werkenbijvoorbeeld.nl", Subject: "Je sollicitatie",
			Body: "Onlangs heb je gesolliciteerd voor Backend Engineer (Utrecht). We hebben besloten dat we je deze keer niet zullen uitnodigen."},
			Update{Company: "voorbeeld", Role: "Backend Engineer", Result: Rejected}},
		{"sender called company/role", Email{FromName: "Fictief/Data Engineer", FromAddress: "job.1@recruitee-mail.com",
			Subject: "Confirmation of your application", Body: "Thank you for applying for the Data Engineer position."},
			Update{Company: "Fictief", Role: "Data Engineer", Result: Waiting}},
		{"not able to move forward", Email{FromAddress: "jobs@voorbeeld.nl", Subject: "Voorbeeld",
			Body: "Thank you for applying. Unfortunately, we will not be able to move forward with your application."},
			Update{Company: "voorbeeld", Result: Rejected}},
		{"interview", Email{FromAddress: "anna@voorbeeld.nl", Subject: "Next step",
			Body: "We would like to invite you to a first interview for the Backend Engineer role."},
			Update{Company: "voorbeeld", Role: "Backend Engineer", Result: Interview}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := ReadUpdates([]Email{tt.email})
			tt.want.Email = tt.email
			if len(got) != 1 || got[0] != tt.want {
				t.Errorf("\n got %+v\nwant %+v", got, tt.want)
			}
		})
	}
	if got := ReadUpdates([]Email{{Subject: "Newsletter", Body: "Ten tips for your next job"}}); len(got) != 0 {
		t.Errorf("a newsletter is not an update: %+v", got)
	}
}

func TestReadResultIgnoresWhatMayHappenLater(t *testing.T) {
	tests := []struct {
		text string
		want Result
	}{
		{"Thank you for applying. If we decide not to move forward, we will let you know.", Waiting},
		{"Thank you for applying. We will tell you whether or not we are not moving forward.", Waiting},
		{"Thank you for applying. If you do not hear from us in 4 weeks, we are not moving forward.", Waiting},
		{"Bedankt voor je sollicitatie. Mochten we niet verder gaan, dan hoor je dat.", Waiting},
		{"Thank you for applying. If you have questions, call us. We are not moving forward.", Rejected},
		{"We looked at whether you fit and are not moving forward.", Rejected},
		{"Thank you for applying. If your background fits, we will contact you to schedule an interview.", Waiting},
		{"If you are still interested, we would like to invite you for an interview.", Interview},
		{"Unfortunately we have decided not to invite you for an interview.", Rejected},
		{"It is disappointing, but we will not invite you for a interview.", Rejected},
		{"Unfortunately, we will not be looking to invite you to the next stage of the interview process.", Rejected},
		{"Daarom nodigen we je niet uit voor een gesprek.", Rejected},
		{"Bedankt voor je sollicitatie. Binnen vijf dagen hoor je of we je uitnodigen voor een gesprek.", Waiting},
		{"Bedankt voor je sollicitatie. We hebben kandidaten gekozen die we uitnodigen voor een gesprek.", Waiting},
		{"Thank you for applying. We will tell you whether we invite you for an interview.", Waiting},
		{"We willen je graag uitnodigen voor een gesprek.", Interview},
		{"If you applied twice, note that we are not moving forward.", Rejected},
	}
	for _, tt := range tests {
		if got := ReadResult(tt.text); got != tt.want {
			t.Errorf("ReadResult(%q) = %q, want %q", tt.text, got, tt.want)
		}
	}
}

func TestFindCompany(t *testing.T) {
	tests := []struct {
		name  string
		email Email
		want  string
	}{
		{"the next sentence is not part of the name", Email{FromAddress: "x@greenhouse.io", Body: "Thank you for applying to Voorbeeld. We will be in touch."}, "Voorbeeld"},
		{"a job title is no company", Email{FromName: "Fictief", FromAddress: "x@greenhouse.io", Subject: "Thanks for applying to Software Engineer"}, "Fictief"},
		{"a recruiter with a name", Email{FromName: "Anna Jansen - Fictief", FromAddress: "x@greenhouse.io"}, "Fictief"},
		{"a service that sends for many companies", Email{FromAddress: "x@candidates.workablemail.com", Subject: "Thanks for applying to Fictief"}, "Fictief"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := FindCompany(tt.email); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestFetchReadsEveryPage(t *testing.T) {
	html := base64.URLEncoding.EncodeToString([]byte("<style>p {}</style><p>Hello</p><p>Thanks</p>"))
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		switch {
		case r.URL.Path != "/messages":
			fmt.Fprintf(w, `{"internalDate": "1796725434000", "payload": {"mimeType": "multipart/alternative",
				"headers": [{"name": "From", "value": "\"Example Jobs\" <jobs@example.com>"}, {"name": "Subject", "value": %q}],
				"parts": [{"mimeType": "text/plain", "body": {"data": "SGk"}}, {"mimeType": "text/html", "body": {"data": %q}}]}}`, r.URL.Path, html)
		case r.URL.Query().Get("pageToken") == "":
			fmt.Fprint(w, `{"messages": [{"id": "a"}, {"id": "b"}], "nextPageToken": "2"}`)
		default:
			fmt.Fprint(w, `{"messages": [{"id": "c"}]}`)
		}
	}))
	defer server.Close()

	emails, err := fetchAll(server.Client(), server.URL)
	if err != nil {
		t.Fatal(err)
	}
	if len(emails) != 3 {
		t.Fatalf("got %d emails, want 3", len(emails))
	}
	want := Email{ID: "c", FromName: "Example Jobs", FromAddress: "jobs@example.com", Subject: "/messages/c", Body: "Hello Thanks", Date: time.UnixMilli(1796725434000)}
	if emails[2] != want {
		t.Errorf("\n got %+v\nwant %+v", emails[2], want)
	}
}
