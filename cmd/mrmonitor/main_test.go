package main

import (
	"bufio"
	"context"
	"io"
	"net/http"
	"strings"
	"testing"
)

func TestRunServesUntilItIsStopped(t *testing.T) {
	ctx, stop := context.WithCancel(t.Context())
	environment := map[string]string{"GITLAB_TOKEN": "made-up", "PORT": "0"}
	reader, writer := io.Pipe()
	stopped := make(chan error, 1)
	defer func() { stop(); <-stopped }()
	go func() {
		defer close(stopped)
		err := run(ctx, func(name string) string { return environment[name] }, writer)
		stopped <- err
		writer.CloseWithError(err)
	}()

	line, err := bufio.NewReader(reader).ReadString('\n')
	if err != nil {
		t.Fatalf("read the address: %v", err)
	}
	_, address, _ := strings.Cut(strings.TrimSpace(line), "ready at ")
	response, err := http.Get(address + "/healthz")
	if err != nil {
		t.Fatalf("GET /healthz: %v", err)
	}
	if err := response.Body.Close(); err != nil {
		t.Errorf("close the body: %v", err)
	}
	if response.StatusCode != http.StatusNoContent {
		t.Errorf("GET /healthz = %d, want 204", response.StatusCode)
	}

	stop()
	if err := <-stopped; err != nil {
		t.Errorf("run() error = %v, want nil after a stop", err)
	}
}

func TestRunStopsWithoutToken(t *testing.T) {
	if err := run(t.Context(), func(string) string { return "" }, io.Discard); err == nil || !strings.Contains(err.Error(), "read_api") {
		t.Errorf("run() error = %v, want one that names the scope of the token", err)
	}
}
