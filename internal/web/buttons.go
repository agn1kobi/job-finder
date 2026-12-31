package web

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/internal/applog"
	"github.com/agn1kobi/job-finder/internal/health"
	"github.com/agn1kobi/job-finder/internal/vacancy"
)

type Collector interface {
	Email(ctx context.Context) (added int, err error)
	Jobs(ctx context.Context) (health.Result, error)
	Backup(ctx context.Context, w io.Writer) error
}

const (
	newJobs = 15
	// Downloading all jobs takes a minute, so a second click soon after uses the same ones.
	jobsStayFresh = 12 * time.Hour
)

var errBusy = errors.New("the last click is still being worked on")

// one keeps a double click from downloading everything twice.
func (web *Server) one(work func() error) error {
	if !web.working.TryLock() {
		return errBusy
	}
	defer web.working.Unlock()
	return work()
}

func (web *Server) checkEmail(w http.ResponseWriter, r *http.Request) {
	var added int
	err := web.one(func() (err error) {
		added, err = web.collector.Email(r.Context())
		return err
	})
	web.finish(w, r, fmt.Sprintf("%d new emails.", added), err)
}

func (web *Server) find(w http.ResponseWriter, r *http.Request) {
	var added int
	err := web.one(func() (err error) {
		if err := web.refreshJobs(r.Context()); err != nil {
			return err
		}
		added, err = web.addJobs(r.Context())
		return err
	})
	web.finish(w, r, fmt.Sprintf("%d new jobs added under \"to apply\".", added), err)
}

func (web *Server) refreshJobs(ctx context.Context) error {
	fresh, err := web.health.IsFresh(ctx, health.Fetch, jobsStayFresh, web.now())
	if err != nil || fresh {
		return err
	}
	_, err = web.collector.Jobs(ctx)
	return err
}

func (web *Server) addJobs(ctx context.Context) (added int, err error) {
	jobs, err := web.jobs.Open(ctx)
	if err != nil {
		return 0, err
	}
	err = web.log.Update(ctx, func(log *applog.Log) error {
		picked := applog.PickMixed(vacancy.Fitting(jobs), log.Entries(), newJobs)
		log.AddShown(picked, web.now())
		added = len(picked)
		return nil
	})
	return added, err
}

func (web *Server) downloadBackup(w http.ResponseWriter, r *http.Request) {
	var file bytes.Buffer
	if err := web.one(func() error { return web.collector.Backup(r.Context(), &file) }); err != nil {
		web.finish(w, r, "", err)
		return
	}
	w.Header().Set("Content-Type", "application/octet-stream")
	w.Header().Set("Content-Disposition", fmt.Sprintf(`attachment; filename="job-finder-%s.dump"`, web.now().Format("2006-01-02")))
	w.Write(file.Bytes())
}
