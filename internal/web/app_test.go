package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

var builtApp = fstest.MapFS{
	"dist/index.html":       {Data: []byte("<title>Job finder</title>")},
	"dist/assets/app-1.js":  {Data: []byte("start()")},
	"dist/assets/app-1.css": {Data: []byte("body {}")},
}

func openApp(files fstest.MapFS, path string) *httptest.ResponseRecorder {
	answer := httptest.NewRecorder()
	serveApp(files)(answer, httptest.NewRequest(http.MethodGet, path, nil))
	return answer
}

func TestTheAppIsSent(t *testing.T) {
	for path, want := range map[string]struct{ content, kind string }{
		"/app/":                {"<title>", "text/html"},
		"/app/applications/7":  {"<title>", "text/html"},
		"/app/assets/app-1.js": {"start()", "text/javascript"},
	} {
		answer := openApp(builtApp, path)
		if !strings.Contains(answer.Body.String(), want.content) || !strings.HasPrefix(answer.Header().Get("Content-Type"), want.kind) {
			t.Errorf("%s: got %s as %s", path, answer.Body, answer.Header().Get("Content-Type"))
		}
	}
}

func TestOnlyFilesWithAChangingNameAreKeptByTheBrowser(t *testing.T) {
	for path, want := range map[string]bool{"/app/": false, "/app/assets/app-1.css": true, "/app/assets/old.css": false} {
		if got := openApp(builtApp, path).Header().Get("Cache-Control") != ""; got != want {
			t.Errorf("%s: got %v, want %v", path, got, want)
		}
	}
}

func TestAFileOfAnOlderVersionIsNotFound(t *testing.T) {
	if got := openApp(builtApp, "/app/assets/app-0.js").Code; got != http.StatusNotFound {
		t.Errorf("got %d", got)
	}
}

func TestAnAppThatIsNotBuiltSaysWhatToDo(t *testing.T) {
	answer := openApp(fstest.MapFS{}, "/app/")
	if answer.Code != http.StatusNotFound || !strings.Contains(answer.Body.String(), "npm") {
		t.Errorf("got %d %s", answer.Code, answer.Body)
	}
}
