package server

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const indexPage = `<div id="root"></div>`

// newTestHandler returns a server that delivers a client of one page and one script.
func newTestHandler(t *testing.T) http.Handler {
	t.Helper()
	webDir := t.TempDir()
	if err := os.Mkdir(filepath.Join(webDir, "assets"), 0o755); err != nil {
		t.Fatal(err)
	}
	for name, content := range map[string]string{
		"index.html":    indexPage,
		"assets/app.js": "script",
	} {
		if err := os.WriteFile(filepath.Join(webDir, name), []byte(content), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return New(Config{Desk: &deskStub{}, WebDir: webDir})
}

func send(handler http.Handler, r *http.Request) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler.ServeHTTP(recorder, r)
	return recorder
}

func newRequest(method, path string) *http.Request {
	r := httptest.NewRequest(method, path, nil)
	r.Host = "localhost:8080"
	return r
}

func TestServerDeliversTheClient(t *testing.T) {
	tests := []struct {
		name       string
		path       string
		wantStatus int
		wantBody   string
		wantCache  string
	}{
		{name: "start page", path: "/", wantStatus: http.StatusOK, wantBody: indexPage, wantCache: "no-cache"},
		{name: "address of a page", path: "/flow", wantStatus: http.StatusOK, wantBody: indexPage, wantCache: "no-cache"},
		{name: "script", path: "/assets/app.js", wantStatus: http.StatusOK, wantBody: "script", wantCache: "public, max-age=31536000, immutable"},
		{name: "script of an older build", path: "/assets/old.js", wantStatus: http.StatusNotFound, wantBody: "404 page not found\n"},
	}
	handler := newTestHandler(t)
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := send(handler, newRequest(http.MethodGet, test.path))

			if response.Code != test.wantStatus || response.Body.String() != test.wantBody {
				t.Errorf("GET %s = %d %q, want %d %q", test.path, response.Code, response.Body, test.wantStatus, test.wantBody)
			}
			if got := response.Header().Get("Cache-Control"); got != test.wantCache {
				t.Errorf("GET %s Cache-Control = %q, want %q", test.path, got, test.wantCache)
			}
		})
	}
}

func TestServerSaysWhenTheClientIsNotBuilt(t *testing.T) {
	response := send(New(Config{Desk: &deskStub{}, WebDir: t.TempDir()}), newRequest(http.MethodGet, "/"))

	if response.Code != http.StatusServiceUnavailable || !strings.Contains(response.Body.String(), "npm run build") {
		t.Errorf("GET / = %d %q, want 503 that names npm run build", response.Code, response.Body)
	}
}

func TestServerAnswersHealthChecks(t *testing.T) {
	if got := send(newTestHandler(t), newRequest(http.MethodGet, "/healthz")).Code; got != http.StatusNoContent {
		t.Errorf("GET /healthz = %d, want 204", got)
	}
}

func TestServerRefusesUnknownRoutes(t *testing.T) {
	response := send(newTestHandler(t), newRequest(http.MethodGet, "/api/unknown"))

	if response.Code != http.StatusNotFound || response.Body.String() != `{"error":{"code":"NOT_FOUND"}}` {
		t.Errorf("GET /api/unknown = %d %s, want 404 NOT_FOUND", response.Code, response.Body)
	}
}

// Another site can point its own name at this machine, and then its pages may
// read what the server answers.
func TestServerAnswersOnlyToTheNamesOfThisMachine(t *testing.T) {
	tests := []struct {
		host string
		want int
	}{
		{host: "localhost:8080", want: http.StatusOK},
		{host: "localhost", want: http.StatusOK},
		{host: "127.0.0.1:8080", want: http.StatusOK},
		{host: "[::1]:8080", want: http.StatusOK},
		{host: "attacker.example:8080", want: http.StatusForbidden},
		{host: "localhost.attacker.example", want: http.StatusForbidden},
		{host: "192.0.2.7:8080", want: http.StatusForbidden},
		{host: "", want: http.StatusForbidden},
	}
	handler := newTestHandler(t)
	for _, test := range tests {
		t.Run(test.host, func(t *testing.T) {
			r := newRequest(http.MethodGet, "/")
			r.Host = test.host
			if got := send(handler, r).Code; got != test.want {
				t.Errorf("GET / with host %q = %d, want %d", test.host, got, test.want)
			}
		})
	}
}

func TestServerRefusesWritesOfOtherSites(t *testing.T) {
	r := newRequest(http.MethodPost, "/api/unknown")
	r.Header.Set("Sec-Fetch-Site", "cross-site")

	response := send(newTestHandler(t), r)

	if response.Code != http.StatusForbidden || response.Body.String() != `{"error":{"code":"CROSS_SITE"}}` {
		t.Errorf("cross-site POST = %d %s, want 403 CROSS_SITE", response.Code, response.Body)
	}
}

func TestServerDeliversPagesOnlyToReaders(t *testing.T) {
	for _, path := range []string{"/", "/healthz"} {
		if got := send(newTestHandler(t), newRequest(http.MethodPost, path)).Code; got != http.StatusMethodNotAllowed {
			t.Errorf("POST %s = %d, want 405", path, got)
		}
	}
}
