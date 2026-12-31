package web

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"

	"github.com/agn1kobi/job-finder/internal/app"
)

var builtApp = fstest.MapFS{
	"dist/index.html":       {Data: []byte("<title>Job finder</title>")},
	"dist/assets/app-1.js":  {Data: []byte("start()")},
	"dist/assets/app-1.css": {Data: []byte("body {}")},
}

// newServer has no database, because nothing here gets that far.
func newServer() *Server {
	web := New(app.New(nil, nil))
	web.files = builtApp
	return web
}

func TestOnThisComputerOnlyItsOwnPagesCanAsk(t *testing.T) {
	for name, tt := range map[string]struct {
		method, address, from string
		want                  int
	}{
		"your own browser":               {http.MethodGet, "http://localhost:8080/", "same-origin", http.StatusOK},
		"a click on another website":     {http.MethodPost, "http://localhost:8080/api/jobs/find", "cross-site", http.StatusForbidden},
		"another name for this computer": {http.MethodGet, "http://evil.example:8080/", "same-origin", http.StatusForbidden},
	} {
		t.Run(name, func(t *testing.T) {
			request := httptest.NewRequest(tt.method, tt.address, nil)
			request.Header.Set("Sec-Fetch-Site", tt.from)
			answer := httptest.NewRecorder()
			newServer().localHandler().ServeHTTP(answer, request)
			if answer.Code != tt.want {
				t.Errorf("got %d, want %d", answer.Code, tt.want)
			}
		})
	}
}
