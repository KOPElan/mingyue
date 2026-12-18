package web

import (
	"embed"
	"io/fs"
	"net/http"
	"path"
	"strings"
)

//go:embed all:dist
var embeddedDist embed.FS

// DistFS returns the embedded web/dist filesystem rooted at dist.
func DistFS() (fs.FS, error) {
	return fs.Sub(embeddedDist, "dist")
}

// SPAHandler serves embedded static frontend assets and falls back to index.html
// for client-side SPA routes (excluding /api/ and /openapi).
func SPAHandler() (http.Handler, error) {
	distFS, err := DistFS()
	if err != nil {
		return nil, err
	}
	fileServer := http.FileServer(http.FS(distFS))

	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if strings.HasPrefix(r.URL.Path, "/api/") ||
			strings.HasPrefix(r.URL.Path, "/openapi") ||
			r.URL.Path == "/dav" ||
			strings.HasPrefix(r.URL.Path, "/dav/") {
			http.NotFound(w, r)
			return
		}

		cleanPath := strings.TrimPrefix(path.Clean(r.URL.Path), "/")
		if cleanPath == "" || cleanPath == "." {
			serveIndexHTML(w, r, distFS)
			return
		}

		// Check if the exact asset exists in distFS.
		if info, err := fs.Stat(distFS, cleanPath); err == nil && !info.IsDir() {
			if strings.HasPrefix(cleanPath, "assets/") {
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			fileServer.ServeHTTP(w, r)
			return
		}

		// Fallback to index.html for Vue Router history mode.
		serveIndexHTML(w, r, distFS)
	}), nil
}

func serveIndexHTML(w http.ResponseWriter, r *http.Request, distFS fs.FS) {
	data, err := fs.ReadFile(distFS, "index.html")
	if err != nil {
		http.Error(w, "frontend index.html missing", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-cache")
	w.WriteHeader(http.StatusOK)
	_, _ = w.Write(data)
}
