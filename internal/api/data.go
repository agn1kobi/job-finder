package api

import (
	"cmp"
	"context"
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/internal/health"
)

type Gmail interface {
	ConnectedSince(ctx context.Context) (time.Time, error)
}

type freshness struct {
	Text   string `json:"text"`
	Bad    bool   `json:"bad"`
	Found  int    `json:"found"`
	Failed int    `json:"failed"`
}

func toFreshness(report []health.Status) []freshness {
	shown := []freshness{}
	for _, status := range report {
		shown = append(shown, freshness(status))
	}
	return shown
}

type status struct {
	Data           []freshness `json:"data"`
	Proposals      int         `json:"proposals"`
	CanUseGmail    bool        `json:"canUseGmail"` // only online
	GmailConnected *time.Time  `json:"gmailConnected"`
}

func (api *API) status(r *http.Request) (status, error) {
	found, err := api.app.Status(r.Context())
	if err != nil {
		return status{}, err
	}
	shown := status{Data: toFreshness(found.Health), Proposals: found.Proposed, CanUseGmail: api.gmail != nil}
	if api.gmail == nil {
		return shown, nil
	}
	since, err := api.gmail.ConnectedSince(r.Context())
	if !since.IsZero() {
		shown.GmailConnected = &since
	}
	return shown, err
}

type brokenPage struct {
	Company    string    `json:"company"`
	Address    string    `json:"address"`
	JobsBefore int       `json:"jobsBefore"`
	Problem    string    `json:"problem"`
	Since      time.Time `json:"since"`
}

type companyNote struct {
	Company string `json:"company"`
	Note    string `json:"note"`
	Avoid   bool   `json:"avoid"`
}

type unmatchedEmail struct {
	linkedEmail
	Company string `json:"company"`
}

type data struct {
	Data            []freshness      `json:"data"`
	BrokenPages     []brokenPage     `json:"brokenPages"`
	CompanyNotes    []companyNote    `json:"companyNotes"`
	UnmatchedEmails []unmatchedEmail `json:"unmatchedEmails"`
}

func (api *API) data(r *http.Request) (data, error) {
	found, err := api.app.Data(r.Context())
	shown := data{
		Data: toFreshness(found.Health), BrokenPages: []brokenPage{}, CompanyNotes: []companyNote{}, UnmatchedEmails: []unmatchedEmail{},
	}
	for _, page := range found.Broken {
		shown.BrokenPages = append(shown.BrokenPages, brokenPage{page.Sponsor.Name, page.Address(), page.Before, page.Problem, page.Since.UTC()})
	}
	for _, note := range found.Notes {
		shown.CompanyNotes = append(shown.CompanyNotes, companyNote{note.Company, note.Text, note.Avoid})
	}
	for _, update := range found.Unmatched {
		email := update.Email
		shown.UnmatchedEmails = append(shown.UnmatchedEmails, unmatchedEmail{
			toEmail(email.ID, email.Date, cmp.Or(email.FromName, email.FromAddress), email.Subject, string(update.Result)), update.Company,
		})
	}
	return shown, err
}
