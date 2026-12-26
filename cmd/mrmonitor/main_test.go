package main

import (
	"bufio"
	"context"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// start runs the app and returns its address and what stops it.
func start(t *testing.T) (address string, stop func() error) {
	t.Helper()
	ctx, cancel := context.WithCancel(t.Context())
	environment := map[string]string{
		"GITLAB_TOKEN":  "made-up",
		"PORT":          "0",
		"DATABASE_PATH": filepath.Join(t.TempDir(), "marks.db"),
	}
	reader, writer := io.Pipe()
	stopped := make(chan error, 1)
	go func() {
		defer close(stopped)
		err := run(ctx, func(name string) string { return environment[name] }, writer)
		stopped <- err
		writer.CloseWithError(err)
	}()
	stop = func() error {
		cancel()
		return <-stopped
	}
	t.Cleanup(func() {
		if err := stop(); err != nil {
			t.Errorf("run() error = %v, want nil after a stop", err)
		}
	})

	line, err := bufio.NewReader(reader).ReadString('\n')
	if err != nil {
		t.Fatalf("read the address: %v", err)
	}
	_, address, _ = strings.Cut(strings.TrimSpace(line), "ready at ")
	return address, stop
}

// getHealth returns the status of the answer.
func getHealth(t *testing.T, address string) int {
	t.Helper()
	response, err := http.Get(address + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Errorf("close the body: %v", err)
	}
	return response.StatusCode
}

func TestRunServesUntilItIsStopped(t *testing.T) {
	address, stop := start(t)

	if status := getHealth(t, address); status != http.StatusNoContent {
		t.Errorf("GET /healthz = %d, want 204", status)
	}

	if err := stop(); err != nil {
		t.Errorf("run() error = %v, want nil after a stop", err)
	}
}

func TestRunStopsWhileABrowserKeepsAConnection(t *testing.T) {
	address, stop := start(t)
	connection, err := net.Dial("tcp", strings.TrimPrefix(address, "http://"))
	if err != nil {
		t.Fatalf("connect: %v", err)
	}
	defer func() {
		if err := connection.Close(); err != nil {
			t.Errorf("close the connection: %v", err)
		}
	}()
	if _, err := io.WriteString(connection, "GET /healthz HTTP/1.1\r\n"); err != nil {
		t.Fatalf("send a part of a request: %v", err)
	}
	// Connections are accepted in order, so the one above was too.
	getHealth(t, address)

	if err := stop(); err != nil {
		t.Errorf("run() error = %v, want nil after a stop", err)
	}
}

func TestHandlerAsksForTheWatchedBranches(t *testing.T) {
	var asked []string
	gitlab := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		answer := `[{"author_email":"mint@example.com","authored_date":"2026-03-01T09:00:00Z","committed_date":"2026-03-01T09:00:00Z"}]`
		if r.Method == http.MethodPost {
			answer = `{"data":{"currentUser":{"mergeRequests":{"nodes":[{"id":"gid://gitlab/MergeRequest/1","project":{"fullPath":"shop/api"},
				"commits":{"nodes":[{"authorEmail":"mint@example.com","authoredDate":"2026-03-01T09:00:00Z","committedDate":"2026-03-01T09:00:00Z"}]}}]}}}}`
		} else {
			asked = append(asked, r.URL.Query().Get("ref_name"))
		}
		if _, err := io.WriteString(w, answer); err != nil {
			t.Errorf("write the answer: %v", err)
		}
	}))
	defer gitlab.Close()
	handler := newHandler(config{
		gitlabURL:       gitlab.URL,
		watchedBranches: []string{"beta", "dev"},
	}, nil)
	request := httptest.NewRequest(http.MethodGet, "/api/deliveries", nil)
	request.Host = "localhost"
	recorder := httptest.NewRecorder()

	handler.ServeHTTP(recorder, request)

	if want := []string{"beta", "dev"}; recorder.Code != http.StatusOK || !slices.Equal(asked, want) {
		t.Errorf("GET /api/deliveries = %d with questions for %v, want 200 for %v", recorder.Code, asked, want)
	}
}

func TestRunStopsWithoutToken(t *testing.T) {
	if err := run(t.Context(), func(string) string { return "" }, io.Discard); err == nil || !strings.Contains(err.Error(), "read_api") {
		t.Errorf("run() error = %v, want one that names the scope of the token", err)
	}
}
