package api

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

type Dependencies struct {
	Ready             func(context.Context) error
	RequestTimeout    time.Duration
	GameService       GameService
	CollectionService CollectionService
}

func NewRouter(deps Dependencies) http.Handler {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Timeout(deps.RequestTimeout))

	r.Get(
		"/ping",
		func(w http.ResponseWriter, r *http.Request) {
			writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
		},
	)

	r.Get("/ready", func(w http.ResponseWriter, r *http.Request) {
		if deps.Ready != nil && deps.Ready(r.Context()) != nil {
			writeError(w, http.StatusServiceUnavailable, "database unavailable")
			return
		}

		writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	gameHandler := NewGameHandler(deps.GameService)
	collectionHandler := NewCollectionHandler(deps.CollectionService)

	r.Route(
		"/api/v1",
		func(r chi.Router) {
			r.Mount("/games", gameHandler.Routes())
			r.Mount("/collection", collectionHandler.Routes())
		},
	)

	return r
}
