package web

import (
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"path"
	"strings"

	"github.com/agn1kobi/job-finder/internal/presentation/api"
)

const (
	appPage    = "dist/index.html"
	assetsPath = "dist/assets/"
)

func serveApp(files fs.FS) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			http.Error(w, "This page is from an older version. Load it again.", http.StatusMethodNotAllowed)
			return
		}
		name, content, err := readApp(files, path.Join("dist", r.URL.Path))
		if err != nil {
			slog.Error("file not read", "path", r.URL.Path, "error", err)
			http.Error(w, "Not found. Is the frontend built? Run: npm --prefix frontend run build", http.StatusNotFound)
			return
		}
		if strings.HasPrefix(name, assetsPath) {
			// The name of these files changes with their content.
			w.Header().Set("Cache-Control", "private, max-age=31536000, immutable")
		}
		w.Header().Set("Content-Type", mime.TypeByExtension(path.Ext(name)))
		api.Send(w, r, http.StatusOK, content)
	}
}

// An address that is not a file is a page inside the app, so that gets index.html.
func readApp(files fs.FS, name string) (found string, content []byte, err error) {
	content, err = fs.ReadFile(files, name)
	if err == nil || strings.HasPrefix(name, assetsPath) {
		return name, content, err
	}
	content, err = fs.ReadFile(files, appPage)
	return appPage, content, err
}
