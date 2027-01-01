// Package web is the server: the Vue app, the API behind it, and who may use them.
package web

import (
	"fmt"
	"io/fs"
	"net"
	"net/http"
	"time"

	"github.com/agn1kobi/job-finder/frontend"
	"github.com/agn1kobi/job-finder/internal/application/command"
	"github.com/agn1kobi/job-finder/internal/application/query"
	"github.com/agn1kobi/job-finder/internal/presentation/api"
)

type Server struct {
	commands *command.Commands
	queries  *query.Queries
	gmail    api.Gmail
	files    fs.FS
}

func New(commands *command.Commands, queries *query.Queries) *Server {
	return &Server{commands: commands, queries: queries, files: frontend.Files}
}

func (web *Server) Serve(port int) error {
	listener, err := net.Listen("tcp", fmt.Sprintf("127.0.0.1:%d", port))
	if err != nil {
		return err
	}
	fmt.Printf("Open http://%s in your browser. Press Ctrl+C to stop.\n", listener.Addr())
	server := &http.Server{Handler: web.localHandler(), ReadHeaderTimeout: 10 * time.Second}
	return server.Serve(listener)
}

// Other websites in your browser can send requests to this computer too. These two
// checks stop them from changing or reading your applications.
func (web *Server) localHandler() http.Handler {
	return onlyLocal(http.NewCrossOriginProtection().Handler(web.routes()))
}

func (web *Server) routes() http.Handler {
	mux := http.NewServeMux()
	answers := api.New(web.commands, web.queries, web.gmail).Routes()
	mux.Handle("/api/", answers)
	mux.Handle("/queue/", answers)
	mux.HandleFunc("/", serveApp(web.files))
	return mux
}

func onlyLocal(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		host, _, err := net.SplitHostPort(r.Host)
		if err != nil || (host != "127.0.0.1" && host != "localhost") {
			http.Error(w, "Open this page as localhost.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}
