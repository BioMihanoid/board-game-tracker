package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"board-game-tracker/internal/app"
	"board-game-tracker/internal/config"
	"board-game-tracker/internal/repository/postgres"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("invalid configuration", "error", err)
		os.Exit(1)
	}

	opts := &slog.HandlerOptions{Level: cfg.Log.Level}
	var handler slog.Handler = slog.NewTextHandler(os.Stdout, opts)
	if cfg.Log.Format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)

	if err := run(cfg); err != nil {
		slog.Error("server error", "error", err)
		os.Exit(1)
	}

	slog.Info("Server exiting")
}

func run(cfg config.Config) error {
	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	var ready func(context.Context) error
	if cfg.Database.Password != "" {
		db, err := postgres.Open(ctx, cfg.Database)
		if err != nil {
			return err
		}

		defer func() {
			if err := db.Close(); err != nil {
				slog.Error("failed to close PostgreSQL pool")
			}
		}()
		ready = db.PingContext
	}

	slog.Warn("Games and collection are stored in memory")
	srv := app.NewServer(cfg.HTTP, ready)

	slog.Info("HTTP-server running", "addr", srv.Addr)

	return app.Serve(ctx, srv, cfg.HTTP.ShutdownTimeout)
}
