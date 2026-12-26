package server

import (
	"net/http"
	"os"
	"path/filepath"
	"strings"
)

// webHandler delivers the built client in dir. Every address that is not a file
// belongs to a page of the client.
func webHandler(dir string) http.Handler {
	files := http.FileServer(http.Dir(dir))
	index := filepath.Join(dir, "index.html")
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet && r.Method != http.MethodHead {
			w.Header().Set("Allow", "GET, HEAD")
			http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
			return
		}
		w.Header().Set("X-Content-Type-Options", "nosniff")
		w.Header().Set("Referrer-Policy", "same-origin")
		isAsset := strings.HasPrefix(r.URL.Path, "/assets/")
		if isFile(dir, r.URL.Path) {
			if isAsset {
				// The name of a built file changes with its content.
				w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
			}
			files.ServeHTTP(w, r)
			return
		}
		if isAsset {
			http.NotFound(w, r)
			return
		}
		page, err := os.ReadFile(index)
		if err != nil {
			http.Error(w, "The web app is not built. Run npm run build.", http.StatusServiceUnavailable)
			return
		}
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		// It fails only when the browser is gone.
		_, _ = w.Write(page)
	})
}

// isFile reports whether dir holds a file, not a folder, with this name.
func isFile(dir, name string) bool {
	file, err := http.Dir(dir).Open(name)
	if err != nil {
		return false
	}
	// The file was not written to, so nothing can get lost.
	defer func() { _ = file.Close() }()
	info, err := file.Stat()
	return err == nil && !info.IsDir()
}
