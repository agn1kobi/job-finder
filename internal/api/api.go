// Package api answers the frontend in JSON.
package api

import (
	"bytes"
	"compress/gzip"
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/agn1kobi/job-finder/internal/application/command"
	"github.com/agn1kobi/job-finder/internal/application/query"
	"github.com/agn1kobi/job-finder/internal/domain/application"
	"github.com/agn1kobi/job-finder/internal/domain/company"
)

type API struct {
	commands *command.Commands
	queries  *query.Queries
	gmail    Gmail
}

// New takes no Gmail on your own computer, where it cannot be connected.
func New(commands *command.Commands, queries *query.Queries, gmail Gmail) *API {
	return &API{commands: commands, queries: queries, gmail: gmail}
}

func (api *API) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/applications", answer(api.applications))
	mux.HandleFunc("GET /api/applications/{id}", answer(api.application))
	mux.HandleFunc("PUT /api/applications/{id}/stage", answer(api.moveTo))
	mux.HandleFunc("GET /api/companies/{id}", answer(api.company))
	mux.HandleFunc("POST /api/companies/{id}/join", answer(api.joinCompany))
	mux.HandleFunc("GET /api/proposals", answer(api.proposals))
	mux.HandleFunc("POST /api/proposals/accept", answer(api.accept))
	mux.HandleFunc("POST /api/proposals/reject", answer(api.reject))
	mux.HandleFunc("GET /api/status", answer(api.status))
	mux.HandleFunc("GET /api/data", answer(api.data))
	mux.HandleFunc("POST /api/jobs/find", answer(api.findJobs))
	mux.HandleFunc("POST /api/email/check", api.checkEmail)
	mux.HandleFunc("POST /api/backup", api.backup)
	return mux
}

type problem struct {
	Problem string `json:"problem"`
}

func answer[T any](work func(*http.Request) (T, error)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		result, err := work(r)
		if err != nil {
			sendProblem(w, r, err)
			return
		}
		sendJSON(w, r, http.StatusOK, result)
	}
}

func sendProblem(w http.ResponseWriter, r *http.Request, err error) {
	status, message := explain(err)
	if status == http.StatusInternalServerError {
		slog.Error("request failed", "path", r.URL.Path, "error", err)
	}
	sendJSON(w, r, status, problem{message})
}

var errUnreadable = errors.New("the request is not in the right form")

func explain(err error) (status int, message string) {
	var refused *application.StageError
	switch {
	case errors.Is(err, errUnreadable):
		return http.StatusBadRequest, err.Error()
	case errors.Is(err, application.ErrNotFound), errors.Is(err, company.ErrNotFound):
		return http.StatusNotFound, err.Error()
	case errors.As(err, &refused), errors.Is(err, application.ErrNothingToChange), errors.Is(err, company.ErrCannotJoin), errors.Is(err, command.ErrBusy):
		return http.StatusConflict, err.Error()
	}
	return http.StatusInternalServerError, "Something went wrong. The log of the server says what."
}

const maxRequest = 1 << 20

func read[T any](r *http.Request) (request T, err error) {
	decoder := json.NewDecoder(http.MaxBytesReader(nil, r.Body, maxRequest))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&request); err != nil {
		return request, errUnreadable
	}
	return request, nil
}

func sendJSON(w http.ResponseWriter, r *http.Request, status int, content any) {
	text, err := json.Marshal(content)
	if err != nil {
		slog.Error("answer not made", "path", r.URL.Path, "error", err)
		http.Error(w, "The answer could not be made.", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "application/json")
	Send(w, r, status, text)
}

func Send(w http.ResponseWriter, r *http.Request, status int, content []byte) {
	w.Header().Set("Vary", "Accept-Encoding")
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		w.WriteHeader(status)
		w.Write(content)
		return
	}
	var small bytes.Buffer
	zip := gzip.NewWriter(&small)
	zip.Write(content) //nolint:errcheck // writing to memory cannot fail
	zip.Close()
	w.Header().Set("Content-Encoding", "gzip")
	w.WriteHeader(status)
	w.Write(small.Bytes())
}
