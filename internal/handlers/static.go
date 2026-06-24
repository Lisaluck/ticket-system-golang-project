package handlers

import (
	"embed"
	"io/fs"
	"net/http"
	"strings"
)

func NewStaticHandler(embedFS embed.FS) (http.HandlerFunc, error) {
	staticFS, err := fs.Sub(embedFS, "frontend/dist")
	if err != nil {
		return nil, err
	}

	fileServer := http.FileServer(http.FS(staticFS))

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			writeError(w, http.StatusMethodNotAllowed, "method not allowed")
			return
		}

		path := strings.TrimPrefix(r.URL.Path, "/")
		if path == "" {
			path = "index.html"
		}

		if _, err := fs.Stat(staticFS, path); err != nil {
			r.URL.Path = "/index.html"
		}

		fileServer.ServeHTTP(w, r)
	}, nil
}
