package app

import (
	"context"
	"errors"
	"net/http"
	"time"

	"board-game-tracker/internal/config"
	"board-game-tracker/internal/handler/api"
	"board-game-tracker/internal/repository/memory"
	"board-game-tracker/internal/service"
)

func NewServer(cfg config.HTTP, ready func(context.Context) error) *http.Server {
	gameRepo := memory.NewGameRepository()
	gameSvc := service.NewGameService(gameRepo)

	collectionRepo := memory.NewCollectionRepository()
	collectionSvc := service.NewCollectionService(collectionRepo, gameRepo)

	router := api.NewRouter(
		api.Dependencies{
			Ready:             ready,
			RequestTimeout:    cfg.RequestTimeout,
			GameService:       gameSvc,
			CollectionService: collectionSvc,
		},
	)

	return &http.Server{
		Addr:              cfg.Addr,
		Handler:           router,
		ReadHeaderTimeout: cfg.ReadHeaderTimeout,
		ReadTimeout:       cfg.ReadTimeout,
		WriteTimeout:      cfg.WriteTimeout,
		IdleTimeout:       cfg.IdleTimeout,
	}
}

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
