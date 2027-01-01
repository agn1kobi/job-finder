package mail

import "testing"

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
			if got, _ := FindCompany(tt.email); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestIsAboutApplication(t *testing.T) {
	for name, tt := range map[string]struct {
		email Email
		want  bool
	}{
		"in the subject":         {Email{Subject: "Je sollicitatie"}, true},
		"in the text":            {Email{Subject: "Hello", Body: "Thank you for APPLYING."}, true},
		"something else":         {Email{Subject: "Lunch?"}, false},
		"only part of a word":    {Email{Subject: "Our applications team"}, false},
		"a list with other jobs": {Email{Subject: "Jobs you applied for", FromAddress: jobAlerts}, false},
	} {
		t.Run(name, func(t *testing.T) {
			if got := IsAboutApplication(tt.email); got != tt.want {
				t.Errorf("got %v", got)
			}
		})
	}
}

func TestReadUpdatesSkipsListsWithOtherJobs(t *testing.T) {
	if got := ReadUpdates([]Email{{Subject: "Thank you for applying", FromAddress: jobAlerts}}); len(got) != 0 {
		t.Errorf("got %+v", got)
	}
}

func TestFindRoleInTheSubject(t *testing.T) {
	for subject, want := range map[string]string{
		"Data Engineer - Bedankt voor je sollicitatie":                      "Data Engineer",
		"Bedankt voor je sollicitatie – Data Engineer":                      "Data Engineer",
		"Application for the position Data Engineer":                        "Data Engineer",
		"Je sollicitatie op de vacature Data Engineer in goede orde":        "Data Engineer",
		"Thank you for applying for the role of Data Engineer (.NET) at Us": "Data Engineer",
	} {
		if got := FindRole(Email{Subject: subject}); got != want {
			t.Errorf("%s: got %q", subject, got)
		}
	}
}

func TestFindCompanyKeepsTheWholeName(t *testing.T) {
	for name, tt := range map[string]struct {
		email Email
		want  string
	}{
		"with its spaces":       {Email{FromAddress: "x@voorbeeldgroep.nl", Subject: "Your application at Voorbeeld Groep"}, "Voorbeeld Groep"},
		"with other letters":    {Email{FromAddress: "x@greenhouse.io", Subject: "Your application at Künstler"}, "Künstler"},
		"not one letter of C++": {Email{FromAddress: "x@greenhouse.io", FromName: "Fictief", Subject: "Your application to C++ things"}, "Fictief"},
		"no title as a name":    {Email{FromAddress: "x@greenhouse.io", FromName: "Data Engineer"}, ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got, _ := FindCompany(tt.email); got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestACompanyIsGuessedFromAPersonsName(t *testing.T) {
	for sender, want := range map[string]bool{"Anna Smith": true, "Fictief Recruitment": false, "Anna - Fictief": false} {
		got := ReadUpdates([]Email{{FromName: sender, FromAddress: "x@greenhouse.io", Body: "We received your application."}})
		if len(got) != 1 || got[0].IsCompanyGuessed != want {
			t.Errorf("%s: got %+v", sender, got)
		}
	}
}

func TestACompanyIsNeverOnlyASpace(t *testing.T) {
	if company, _ := FindCompany(Email{FromAddress: "jobs@ .com"}); company != "" {
		t.Errorf("got %q", company)
	}
}
