package web

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"html/template"
	"net/http"
	"os"
	"time"
)

//go:embed email.html
var emailHTML string

var emailTemplate = template.Must(template.New("email").Parse(emailHTML))

// Google Cloud ends a request after five minutes, so stop before that.
const emailTime = 4 * time.Minute

func (web *Server) checkEmail(w http.ResponseWriter, r *http.Request) {
	ctx, stop := context.WithTimeout(r.Context(), emailTime)
	defer stop()
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	sendNow(w, emailTemplate, "top", nil)
	var added int
	err := web.one(func() (err error) {
		added, err = web.collector.Email(ctx, func(done, total int) {
			sendNow(w, emailTemplate, "progress", struct{ Done, Total int }{done, total})
		})
		return err
	})
	switch {
	case errors.Is(err, context.DeadlineExceeded) && added > 0:
		sendNow(w, emailTemplate, "more", added)
	case err != nil:
		sendNow(w, emailTemplate, "failed", err.Error())
	default:
		sendNow(w, emailTemplate, "done", added)
	}
}

func sendNow(w http.ResponseWriter, page *template.Template, name string, data any) {
	if err := page.ExecuteTemplate(w, name, data); err != nil {
		fmt.Fprintln(os.Stderr, "page:", err)
	}
	if err := http.NewResponseController(w).Flush(); err != nil {
		fmt.Fprintln(os.Stderr, "page:", err)
	}
}
