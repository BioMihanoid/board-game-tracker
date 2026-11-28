package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"
	"time"

	"board-game-tracker/internal/app"
)

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))
	slog.SetDefault(logger)

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	srv := app.NewServer(":8080")

	slog.Info("HTTP-server running", "addr", srv.Addr)

	if err := app.Serve(ctx, srv, 5*time.Second); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}

	slog.Info("Server exiting")
}
