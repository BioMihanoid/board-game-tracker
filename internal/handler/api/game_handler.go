package api

import (
	"context"
	"net/http"

	"github.com/go-chi/chi/v5"

	"board-game-tracker/internal/models"
)

type GameService interface {
	AddGame(ctx context.Context, game *models.Game) (*models.Game, error)
	GetGameByID(ctx context.Context, id string) (*models.Game, error)
	UpdateGame(ctx context.Context, patch *models.GamePatch) (*models.Game, error)
	GetAllGames(ctx context.Context) ([]*models.Game, error)
	DeleteGame(ctx context.Context, id string) error
}

type GameHandler struct {
	service GameService
}

func NewGameHandler(service GameService) *GameHandler {
	return &GameHandler{
		service: service,
	}
}

func (h *GameHandler) Routes() chi.Router {
	r := chi.NewRouter()

	r.Post("/", h.Create)
	r.Get("/", h.GetAllGame)
	r.Get("/{id}", h.GetGameById)
	r.Put("/{id}", h.UpdateGame)
	r.Delete("/{id}", h.DeleteGame)

	return r
}

func (h *GameHandler) Create(w http.ResponseWriter, r *http.Request) {
	var req CreateGameRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	if req.Name == "" {
		writeError(w, http.StatusBadRequest, "title is required")
		return
	}

	if req.Publisher == "" {
		writeError(w, http.StatusBadRequest, "publisher is required")
		return
	}

	game, err := h.service.AddGame(
		r.Context(),
		&models.Game{
			Name:               req.Name,
			OriginalName:       req.OriginalName,
			Publisher:          req.Publisher,
			Genres:             req.Genres,
			Type:               req.Type,
			BaseGameID:         req.BaseGameID,
			ReleaseYear:        req.ReleaseYear,
			MinPlayers:         req.MinPlayers,
			MaxPlayers:         req.MaxPlayers,
			BestPlayers:        req.BestPlayers,
			MinPlaytimeMinutes: req.MinPlaytimeMinutes,
			MaxPlaytimeMinutes: req.MaxPlaytimeMinutes,
			Cost:               req.Cost,
		},
	)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusCreated, newGameResponse(game))
}

func (h *GameHandler) GetGameById(w http.ResponseWriter, r *http.Request) {
	game, err := h.service.GetGameByID(r.Context(), chi.URLParam(r, "id"))
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newGameResponse(game))
}

func (h *GameHandler) UpdateGame(w http.ResponseWriter, r *http.Request) {
	var req UpdateGameRequest
	if err := decodeJSON(w, r, &req); err != nil {
		writeError(w, http.StatusBadRequest, err.Error())
		return
	}

	patch := &models.GamePatch{
		ID:                 chi.URLParam(r, "id"),
		Name:               req.Name,
		OriginalName:       req.OriginalName,
		Publisher:          req.Publisher,
		Genres:             req.Genres,
		Type:               req.Type,
		BaseGameID:         req.BaseGameID,
		ReleaseYear:        req.ReleaseYear,
		MinPlayers:         req.MinPlayers,
		MaxPlayers:         req.MaxPlayers,
		BestPlayers:        req.BestPlayers,
		MinPlaytimeMinutes: req.MinPlaytimeMinutes,
		MaxPlaytimeMinutes: req.MaxPlaytimeMinutes,
		Cost:               req.Cost,
	}

	game, err := h.service.UpdateGame(r.Context(), patch)
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newGameResponse(game))
}

func (h *GameHandler) GetAllGame(w http.ResponseWriter, r *http.Request) {
	games, err := h.service.GetAllGames(r.Context())
	if err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, newGameResponses(games))
}

func (h *GameHandler) DeleteGame(w http.ResponseWriter, r *http.Request) {
	if err := h.service.DeleteGame(r.Context(), chi.URLParam(r, "id")); err != nil {
		writeServiceError(w, err)
		return
	}

	writeJSON(w, http.StatusOK, map[string]string{"status": "ok"})
}
