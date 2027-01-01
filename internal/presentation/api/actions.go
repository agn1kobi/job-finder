package api

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"time"
)

type foundJobs struct {
	Added []string `json:"added"`
}

func (api *API) findJobs(r *http.Request) (foundJobs, error) {
	ids, err := api.commands.FindJobs(r.Context())
	return foundJobs{Added: append([]string{}, ids...)}, err
}

// A limit, not a wait: Google Cloud ends a request after five minutes, so stop before that.
const stopCheckingEmailAfter = 4 * time.Minute

// progressLine is for work that takes minutes. The last line has the result or the problem.
type progressLine struct {
	Done  int `json:"done"`
	Total int `json:"total"`
}

type emailResult struct {
	Added int  `json:"added"`
	More  bool `json:"more"` // there was no time for all of them, so ask again
}

func (api *API) checkEmail(w http.ResponseWriter, r *http.Request) {
	ctx, stop := context.WithTimeout(r.Context(), stopCheckingEmailAfter)
	defer stop()
	w.Header().Set("Content-Type", "application/x-ndjson")
	added, err := api.commands.CheckEmail(ctx, func(done, total int) { sendLine(w, progressLine{done, total}) })
	outOfTime := errors.Is(err, context.DeadlineExceeded) && added > 0
	if err != nil && !outOfTime {
		slog.Error("email not checked", "error", err)
		sendLine(w, problem{err.Error()})
		return
	}
	sendLine(w, emailResult{Added: added, More: outOfTime})
}

func sendLine(w http.ResponseWriter, line any) {
	if err := json.NewEncoder(w).Encode(line); err != nil {
		slog.Error("progress not sent", "error", err)
	}
	if err := http.NewResponseController(w).Flush(); err != nil {
		slog.Error("progress not sent", "error", err)
	}
}

func (api *API) backup(w http.ResponseWriter, r *http.Request) {
	var file bytes.Buffer
	if err := api.commands.Backup(r.Context(), &file); err != nil {
		sendProblem(w, r, err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="job-finder-%s.dump"`, api.commands.Now().Format(time.DateOnly)))
	w.Write(file.Bytes())
}
