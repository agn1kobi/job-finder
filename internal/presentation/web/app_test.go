package web

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
)

func openApp(files fstest.MapFS, path string) *httptest.ResponseRecorder {
	answer := httptest.NewRecorder()
	serveApp(files)(answer, httptest.NewRequest(http.MethodGet, path, nil))
	return answer
}

func TestTheAppIsSent(t *testing.T) {
	for path, want := range map[string]struct{ content, kind string }{
		"/":                {"<title>", "text/html"},
		"/applications/7":  {"<title>", "text/html"},
		"/assets/app-1.js": {"start()", "text/javascript"},
	} {
		answer := openApp(builtApp, path)
		if !strings.Contains(answer.Body.String(), want.content) || !strings.HasPrefix(answer.Header().Get("Content-Type"), want.kind) {
			t.Errorf("%s: got %s as %s", path, answer.Body, answer.Header().Get("Content-Type"))
		}
	}
}

func TestOnlyFilesWithAChangingNameAreKeptByTheBrowser(t *testing.T) {
	for path, want := range map[string]bool{"/": false, "/assets/app-1.css": true, "/assets/old.css": false} {
		if got := openApp(builtApp, path).Header().Get("Cache-Control") != ""; got != want {
			t.Errorf("%s: got %v, want %v", path, got, want)
		}
	}
}

func TestAFileOfAnOlderVersionIsNotFound(t *testing.T) {
	if got := openApp(builtApp, "/assets/app-0.js").Code; got != http.StatusNotFound {
		t.Errorf("got %d", got)
	}
}

func TestAnAppThatIsNotBuiltSaysWhatToDo(t *testing.T) {
	answer := openApp(fstest.MapFS{}, "/")
	if answer.Code != http.StatusNotFound || !strings.Contains(answer.Body.String(), "npm") {
		t.Errorf("got %d %s", answer.Code, answer.Body)
	}
}

func TestAClickOnAnOldPageDoesNotLookSaved(t *testing.T) {
	answer := httptest.NewRecorder()
	serveApp(builtApp)(answer, httptest.NewRequest(http.MethodPost, "/mark", nil))
	if answer.Code != http.StatusMethodNotAllowed {
		t.Errorf("got %d", answer.Code)
	}
}
