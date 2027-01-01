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
	"github.com/agn1kobi/job-finder/internal/application/failure"
	"github.com/agn1kobi/job-finder/internal/application/query"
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
	mux.HandleFunc("PUT /api/applications/{id}/original", answer(api.markDuplicate))
	mux.HandleFunc("DELETE /api/applications/{id}/original", answer(api.unmarkDuplicate))
	mux.HandleFunc("GET /api/applications/{id}/letter", answer(api.letter))
	mux.HandleFunc("PUT /api/applications/{id}/letter", answer(api.saveLetter))
	mux.HandleFunc("POST /api/applications/{id}/letter/job", answer(api.readJob))
	mux.HandleFunc("GET /api/companies", answer(api.companies))
	mux.HandleFunc("GET /api/companies/{id}", answer(api.company))
	mux.HandleFunc("POST /api/companies/{id}/join", answer(api.joinCompany))
	mux.HandleFunc("PUT /api/companies/{id}/looked-at", answer(api.lookAtCompany))
	mux.HandleFunc("DELETE /api/companies/{id}/looked-at", answer(api.forgetLook))
	mux.HandleFunc("PUT /api/companies/{id}/website", answer(api.correctWebsite))
	mux.HandleFunc("GET /api/emails/unclear", answer(api.unclearEmails))
	mux.HandleFunc("POST /api/emails/{id}/ignore", answer(api.ignoreEmail))
	mux.HandleFunc("PUT /api/emails/{id}/application", answer(api.placeEmail))
	mux.HandleFunc("POST /api/emails/{id}/application", answer(api.addFromEmail))
	mux.HandleFunc("GET /api/status", answer(api.status))
	mux.HandleFunc("POST /api/jobs/find", answer(api.findJobs))
	mux.HandleFunc("POST /api/jobs/refresh", answer(api.start("jobs")))
	mux.HandleFunc("POST /api/email/check", answer(api.start("email")))
	mux.HandleFunc("POST /api/register/download", answer(api.downloadRegister))
	mux.HandleFunc("POST /api/websites/find", answer(api.start("websites")))
	mux.HandleFunc("POST /api/backup", api.backup)
	mux.HandleFunc("GET /api/work", answer(api.work))
	mux.HandleFunc("POST /queue/{id}/{part}", answer(api.doPart))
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
	switch {
	case errors.Is(err, errUnreadable):
		return http.StatusBadRequest, err.Error()
	case failure.IsNotFound(err):
		return http.StatusNotFound, err.Error()
	case failure.IsRefused(err):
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
