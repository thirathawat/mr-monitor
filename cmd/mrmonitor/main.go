// Command mrmonitor serves a web app that shows which GitLab merge requests wait
// for the person who runs it.
package main

import (
	"context"
	"io"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	// The browser names a time zone, and not every computer has the list of them.
	_ "time/tzdata"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	err := run(ctx, os.Getenv, os.Stdout)
	stop()
	if err != nil {
		slog.Error("mrmonitor stopped", "error", err)
		os.Exit(1)
	}
}

// run serves the app until ctx is done and writes its address to output.
func run(ctx context.Context, getenv func(string) string, output io.Writer) error {
	config, err := readConfig(getenv)
	if err != nil {
		return err
	}
	return serve(ctx, config, output)
}
