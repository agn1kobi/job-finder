package application

import "github.com/agn1kobi/job-finder/internal/domain/mail"

type Link struct {
	Update        mail.Update // has only the id of the email when it says nothing new
	ApplicationID string      // empty when we cannot tell
}

// Link gives every email its application. What we cannot tell from an email itself, we can
// from its conversation, when the others in it are all about one application.
func (log *Log) Link(updates []mail.Update, conversations map[string]string) []Link {
	var links []Link
	linked := map[string]bool{}
	for _, update := range updates {
		link := Link{Update: update}
		if row, _ := log.ApplicationOf(update); row != nil {
			link.ApplicationID = row.ID
		}
		links = append(links, link)
		linked[update.Email.ID] = true
	}
	about := aboutOne(links, conversations)
	for i := range links {
		if links[i].ApplicationID == "" {
			links[i].ApplicationID = about[conversations[links[i].Update.Email.ID]]
		}
	}
	for email, conversation := range conversations {
		if id := about[conversation]; id != "" && !linked[email] {
			links = append(links, Link{Update: mail.Update{Email: mail.Email{ID: email}}, ApplicationID: id})
		}
	}
	return links
}

// aboutOne has the application of each conversation, empty when it is about more than one.
func aboutOne(links []Link, conversations map[string]string) map[string]string {
	about := map[string]string{}
	for _, link := range links {
		conversation := conversations[link.Update.Email.ID]
		if conversation == "" || link.ApplicationID == "" {
			continue
		}
		if known, found := about[conversation]; found && known != link.ApplicationID {
			about[conversation] = ""
		} else {
			about[conversation] = link.ApplicationID
		}
	}
	return about
}
