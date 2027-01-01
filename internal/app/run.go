package app

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"time"

	"board-game-tracker/internal/config"
	"board-game-tracker/internal/repository/postgres"
	"board-game-tracker/internal/repository/postgres/migrations"
)

// Run starts the HTTP API or executes a migration command.
func Run(ctx context.Context, args []string, serve func(context.Context, *http.Server, time.Duration) error) error {
	var command string
	if len(args) > 0 {
		if len(args) != 2 || args[0] != "migrate" || (args[1] != "up" && args[1] != "down" && args[1] != "status") {
			return errors.New("usage: api [migrate up|down|status]")
		}

		command = args[1]
	}

	cfg, err := config.Load()
	if err != nil {
		return err
	}

	if command != "" && cfg.Database.Password == "" {
		return errors.New("POSTGRES_PASSWORD is required for migrations")
	}

	opts := &slog.HandlerOptions{Level: cfg.Log.Level}
	var handler slog.Handler = slog.NewTextHandler(os.Stdout, opts)
	if cfg.Log.Format == "json" {
		handler = slog.NewJSONHandler(os.Stdout, opts)
	}

	logger := slog.New(handler)
	slog.SetDefault(logger)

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

		if command != "" || cfg.Database.AutoMigrate {
			if err := migrate(ctx, db, command); err != nil {
				return err
			}
		}

		if command != "" {
			return nil
		}

		ready = db.PingContext
	}

	slog.Warn("Games and collection are stored in memory")
	srv := NewServer(cfg.HTTP, ready)

	slog.Info("HTTP-server running", "addr", srv.Addr)

	return serve(ctx, srv, cfg.HTTP.ShutdownTimeout)
}

// An empty command applies pending migrations during HTTP startup.
func migrate(ctx context.Context, db *sql.DB, command string) error {
	provider, err := migrations.New(db)
	if err != nil {
		return err
	}

	switch command {
	case "", "up":
		_, err = provider.Up(ctx)
	case "down":
		_, err = provider.Down(ctx)
	}

	if err != nil {
		return fmt.Errorf("database migration: %w", err)
	}

	if command == "" {
		return nil
	}

	statuses, err := provider.Status(ctx)
	if err != nil {
		return err
	}

	for _, status := range statuses {
		fmt.Printf("%s\t%s\n", status.State, status.Source.Path)
	}

	return nil
}
