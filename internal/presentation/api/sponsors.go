package api

import (
	"log/slog"
	"net/http"
	"time"
)

type registerResult struct {
	Companies int `json:"companies"`
}

func (api *API) downloadRegister(r *http.Request) (registerResult, error) {
	count, err := api.commands.DownloadRegister(r.Context())
	return registerResult{count}, err
}

// A limit, not a wait: no new part starts after this. The last one then has two minutes until Google Cloud ends the request.
const stopSearchingAfter = 3 * time.Minute

type websitesResult struct {
	Checked int  `json:"checked"`
	More    bool `json:"more"` // there was no time for all of them, so ask again
}

func (api *API) findWebsites(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/x-ndjson")
	checked, more, err := api.commands.FindWebsites(r.Context(), stopSearchingAfter, func(done, total int) { sendLine(w, progressLine{done, total}) })
	if err != nil {
		slog.Error("websites not found", "error", err)
		sendLine(w, problem{err.Error()})
		return
	}
	sendLine(w, websitesResult{checked, more})
}
