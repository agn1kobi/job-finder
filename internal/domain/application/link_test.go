package application

import (
	"testing"

	"github.com/agn1kobi/job-finder/internal/domain/mail"
)

// linksIn has an email about each of two applications, and one that does not say for which.
func linksIn(conversations map[string]string) map[string]string {
	log := &Log{Applications: []*Application{
		{ID: "1", Company: "Example", Role: "Backend Developer", Stage: Applied},
		{ID: "2", Company: "Example", Role: "Data Engineer", Stage: Applied},
	}}
	found := map[string]string{}
	for _, link := range log.Read([]mail.Update{
		{Company: "Example", Role: "Backend Developer", Result: mail.Waiting, Email: mail.Email{ID: "backend"}},
		{Company: "Example", Role: "Data Engineer", Result: mail.Waiting, Email: mail.Email{ID: "data"}},
		{Company: "Example", Result: mail.Rejected, Email: mail.Email{ID: "unclear"}},
	}, conversations) {
		found[link.Update.Email.ID] = ""
		if link.Application != nil {
			found[link.Update.Email.ID] = link.Application.ID
		}
	}
	return found
}

func TestLinkByConversation(t *testing.T) {
	for name, tt := range map[string]struct {
		conversations map[string]string
		email, want   string
	}{
		"what the email says":                 {nil, "data", "2"},
		"no conversation":                     {nil, "unclear", ""},
		"a conversation about one":            {map[string]string{"backend": "a", "unclear": "a"}, "unclear", "1"},
		"a conversation about two":            {map[string]string{"backend": "a", "data": "a", "unclear": "a"}, "unclear", ""},
		"another conversation":                {map[string]string{"backend": "a", "unclear": "b"}, "unclear", ""},
		"an email without news, about one":    {map[string]string{"backend": "a", "lunch": "a"}, "lunch", "1"},
		"its own text wins":                   {map[string]string{"backend": "a", "data": "a"}, "data", "2"},
		"emails without a conversation apart": {map[string]string{"backend": "", "unclear": ""}, "unclear", ""},
	} {
		t.Run(name, func(t *testing.T) {
			if got := linksIn(tt.conversations)[tt.email]; got != tt.want {
				t.Errorf("got %q, want %q", got, tt.want)
			}
		})
	}
}

func TestAnEmailWithoutNewsInAnUnclearConversationGetsNoLink(t *testing.T) {
	if got := linksIn(map[string]string{"backend": "a", "data": "a", "lunch": "a"}); len(got) != 3 {
		t.Errorf("got %v", got)
	}
}
