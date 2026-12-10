package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/go-brick-template/go-brick-template/internal/application"
)

func main() {
	if code := run(); code != 0 {
		os.Exit(code)
	}
}

// run runs the application and returns the process exit code. The signal
// context is stopped via defer, which os.Exit in main would skip.
func run() int {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	if err := application.Run(ctx); err != nil {
		slog.Error("application stopped", "error", err)
		return 1
	}
	return 0
}
