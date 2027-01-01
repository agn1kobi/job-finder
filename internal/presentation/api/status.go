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
	Text string `json:"text"`
	Bad  bool   `json:"bad"`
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
	Unclear        int         `json:"unclear"`     // emails
	CanUseGmail    bool        `json:"canUseGmail"` // only online
	GmailConnected *time.Time  `json:"gmailConnected"`
}

func (api *API) status(r *http.Request) (status, error) {
	found, err := api.queries.Status(r.Context())
	if err != nil {
		return status{}, err
	}
	shown := status{Data: toFreshness(found.Health), Unclear: found.Unclear, CanUseGmail: api.gmail != nil}
	if api.gmail == nil {
		return shown, nil
	}
	since, err := api.gmail.ConnectedSince(r.Context())
	if !since.IsZero() {
		shown.GmailConnected = &since
	}
	return shown, err
}
