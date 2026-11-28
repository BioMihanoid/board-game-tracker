// Package app wires the HTTP API dependencies and runs the server.
package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"board-game-tracker/internal/handler/api"
	"board-game-tracker/internal/repository/memory"
	"board-game-tracker/internal/service"
)

// NewServer builds an HTTP server with all dependencies wired in.
func NewServer(addr string) *http.Server {
	gameRepo := memory.NewGameRepository()
	gameSvc := service.NewGameService(gameRepo)

	collectionRepo := memory.NewCollectionRepository()
	collectionSvc := service.NewCollectionService(collectionRepo, gameRepo)

	router := api.NewRouter(
		api.Dependencies{
			GameService:       gameSvc,
			CollectionService: collectionSvc,
		},
	)

	return &http.Server{
		Addr:              addr,
		Handler:           router,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      15 * time.Second,
		IdleTimeout:       60 * time.Second,
	}
}

// Serve runs the server until ctx is canceled or the server fails to listen.
func Serve(ctx context.Context, srv *http.Server, shutdownTimeout time.Duration) error {
	errCh := make(chan error, 1)

	go func() {
		err := srv.ListenAndServe()
		if errors.Is(err, http.ErrServerClosed) {
			err = nil
		}

		errCh <- err
	}()

	select {
	case err := <-errCh:
		return err
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		return srv.Shutdown(shutdownCtx)
	}
}
