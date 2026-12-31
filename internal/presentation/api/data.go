package api

import (
	"context"
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/internal/application/query"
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

func toFreshness(report []query.Freshness) []freshness {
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
	found, err := api.queries.Status(r.Context())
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
	found, err := api.queries.Data(r.Context())
	shown := data{
		Data: toFreshness(found.Health), BrokenPages: []brokenPage{}, CompanyNotes: []companyNote{}, UnmatchedEmails: []unmatchedEmail{},
	}
	for _, page := range found.Broken {
		shown.BrokenPages = append(shown.BrokenPages, brokenPage(page))
	}
	for _, note := range found.Notes {
		shown.CompanyNotes = append(shown.CompanyNotes, companyNote(note))
	}
	for _, email := range found.Unmatched {
		shown.UnmatchedEmails = append(shown.UnmatchedEmails, unmatchedEmail{linkedEmail(email.Email), email.Company})
	}
	return shown, err
}
