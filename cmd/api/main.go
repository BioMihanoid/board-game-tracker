package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"board-game-tracker/internal/app"
)

func main() {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	err := app.Run(ctx, os.Args[1:], app.Serve)
	stop()
	if err != nil {
		slog.Error("API command failed", "error", err)
		os.Exit(1)
	}
}
