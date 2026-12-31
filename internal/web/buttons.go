package web

import (
	"bytes"
	"errors"
	"fmt"
	"net/http"
	"strings"

	"github.com/agn1kobi/job-finder/internal/applog"
)

func (web *Server) find(w http.ResponseWriter, r *http.Request) {
	ids, err := web.app.FindJobs(r.Context())
	web.finish(w, r, fmt.Sprintf("%d new jobs added under \"to apply\".", len(ids)), err)
}

func (web *Server) downloadBackup(w http.ResponseWriter, r *http.Request) {
	var file bytes.Buffer
	if err := web.app.Backup(r.Context(), &file); err != nil {
		web.finish(w, r, "", err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="job-finder-%s.dump"`, web.app.Now().Format("2006-01-02")))
	w.Write(file.Bytes())
}

func (web *Server) mark(w http.ResponseWriter, r *http.Request) {
	message, err := web.markRow(r)
	web.finish(w, r, message, err)
}

func (web *Server) markRow(r *http.Request) (message string, err error) {
	id, err := idOf(r)
	if err != nil {
		return "", err
	}
	action := applog.Action(r.FormValue("action"))
	row, err := web.app.Mark(r.Context(), id, action)
	if err != nil {
		return "", err
	}
	return fmt.Sprintf("%s: %s is now marked %q.", row.Company, row.Role, action), nil
}

func (web *Server) flag(w http.ResponseWriter, r *http.Request) {
	web.finish(w, r, "Saved your note for Claude.", web.saveFlag(r))
}

func (web *Server) saveFlag(r *http.Request) error {
	note := strings.TrimSpace(r.FormValue("note"))
	if note == "" {
		return errors.New("write what is wrong first")
	}
	id, err := idOf(r)
	if err != nil {
		return err
	}
	return web.app.Flag(r.Context(), id, note)
}
