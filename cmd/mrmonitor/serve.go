package main

import (
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"time"

	"github.com/thirathawat/mr-monitor/internal/delivery"
	"github.com/thirathawat/mr-monitor/internal/flow"
	"github.com/thirathawat/mr-monitor/internal/gitlab"
	"github.com/thirathawat/mr-monitor/internal/review"
	"github.com/thirathawat/mr-monitor/internal/server"
	"github.com/thirathawat/mr-monitor/internal/sqlite"
)

// shutdownTimeout is usually enough to save a mark. An answer that still waits for GitLab is
// not worth more, because its reader wants to stop the app.
const shutdownTimeout = time.Second

// serve answers requests until ctx is done.
func serve(ctx context.Context, config config, output io.Writer) (err error) {
	database, err := sqlite.Open(ctx, config.databasePath)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, database.Close()) }()
	listener, err := (&net.ListenConfig{}).Listen(ctx, "tcp", net.JoinHostPort(config.host, config.port))
	if err != nil {
		return err
	}
	httpServer := &http.Server{
		Handler:           newHandler(config, database.Marks(config.gitlabURL)),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       30 * time.Second,
		// Longer than the client waits, because one answer takes several from GitLab.
		WriteTimeout:   2 * time.Minute,
		IdleTimeout:    time.Minute,
		MaxHeaderBytes: 16 << 10,
	}
	if _, err := fmt.Fprintf(output, "MR Monitor is ready at http://localhost:%d\n", listener.Addr().(*net.TCPAddr).Port); err != nil {
		return errors.Join(err, listener.Close())
	}
	failed := make(chan error, 1)
	go func() { failed <- httpServer.Serve(listener) }()

	select {
	case err := <-failed:
		return err
	case <-ctx.Done():
	}
	shutdown, cancel := context.WithTimeout(context.WithoutCancel(ctx), shutdownTimeout)
	defer cancel()
	err = httpServer.Shutdown(shutdown)
	if errors.Is(err, context.DeadlineExceeded) {
		// A browser can keep a connection that it does not use.
		return httpServer.Close()
	}
	return err
}

// newHandler connects the rules to GitLab and the marks, and the server to the rules.
func newHandler(config config, marks review.MarkStore) http.Handler {
	client := gitlab.NewClient(config.gitlabURL, config.gitlabToken)
	return server.New(server.Config{
		Desk:       review.NewDesk(client, marks),
		Deliveries: delivery.NewReporter(client, config.watchedBranches),
		Flow:       flow.NewReporter(client),
		WebDir:     config.webDir,
	})
}
