package api

import (
	"time"

	"board-game-tracker/internal/models"
	"board-game-tracker/internal/optional"
)

// --- GAMES ---

type CreateGameRequest struct {
	Name               string          `json:"name"`
	OriginalName       string          `json:"original_name"`
	Publisher          string          `json:"publisher"`
	Genres             []string        `json:"genres"`
	Type               models.GameType `json:"type"`
	BaseGameID         *string         `json:"base_game_id"`
	ReleaseYear        int             `json:"release_year"`
	MinPlayers         int             `json:"min_players"`
	MaxPlayers         int             `json:"max_players"`
	BestPlayers        []int           `json:"best_players"`
	MinPlaytimeMinutes int             `json:"min_playtime_minutes"`
	MaxPlaytimeMinutes int             `json:"max_playtime_minutes"`
	Cost               float64         `json:"cost"`
}

type UpdateGameRequest struct {
	Name               optional.Value[string]          `json:"name"`
	OriginalName       optional.Value[string]          `json:"original_name"`
	Publisher          optional.Value[string]          `json:"publisher"`
	Genres             optional.Value[[]string]        `json:"genres"`
	Type               optional.Value[models.GameType] `json:"type"`
	BaseGameID         optional.Value[*string]         `json:"base_game_id"`
	ReleaseYear        optional.Value[int]             `json:"release_year"`
	MinPlayers         optional.Value[int]             `json:"min_players"`
	MaxPlayers         optional.Value[int]             `json:"max_players"`
	BestPlayers        optional.Value[[]int]           `json:"best_players"`
	MinPlaytimeMinutes optional.Value[int]             `json:"min_playtime_minutes"`
	MaxPlaytimeMinutes optional.Value[int]             `json:"max_playtime_minutes"`
	Cost               optional.Value[float64]         `json:"cost"`
}

type GameResponse struct {
	ID                 string          `json:"id"`
	BaseGameID         *string         `json:"base_game_id,omitempty"`
	Name               string          `json:"name"`
	OriginalName       string          `json:"original_name"`
	Publisher          string          `json:"publisher"`
	Genres             []string        `json:"genres"`
	Type               models.GameType `json:"type"`
	ReleaseYear        int             `json:"release_year"`
	MinPlayers         int             `json:"min_players"`
	MaxPlayers         int             `json:"max_players"`
	BestPlayers        []int           `json:"best_players"`
	MinPlaytimeMinutes int             `json:"min_playtime_minutes"`
	MaxPlaytimeMinutes int             `json:"max_playtime_minutes"`
	Cost               float64         `json:"cost"`
	CreatedAt          time.Time       `json:"created_at"`
	UpdatedAt          time.Time       `json:"updated_at"`
}

func newGameResponse(game *models.Game) GameResponse {
	return GameResponse{
		ID:                 game.ID,
		BaseGameID:         game.BaseGameID,
		Name:               game.Name,
		OriginalName:       game.OriginalName,
		Publisher:          game.Publisher,
		Genres:             game.Genres,
		Type:               game.Type,
		ReleaseYear:        game.ReleaseYear,
		MinPlayers:         game.MinPlayers,
		MaxPlayers:         game.MaxPlayers,
		BestPlayers:        game.BestPlayers,
		MinPlaytimeMinutes: game.MinPlaytimeMinutes,
		MaxPlaytimeMinutes: game.MaxPlaytimeMinutes,
		Cost:               game.Cost,
		CreatedAt:          game.CreatedAt,
		UpdatedAt:          game.UpdatedAt,
	}
}

func newGameResponses(games []*models.Game) []GameResponse {
	resp := make([]GameResponse, 0, len(games))
	for _, game := range games {
		resp = append(resp, newGameResponse(game))
	}

	return resp
}

// --- COLLECTIONS ---

type AddGameCollectionRequest struct {
	GameID        string                  `json:"game_id"`
	Status        models.CollectionStatus `json:"status"`
	Condition     models.ItemCondition    `json:"condition"`
	PurchasePrice *int                    `json:"purchase_price"`
	Notes         string                  `json:"notes"`
}

type GetAllGamesRequest struct {
	Status models.CollectionStatus `json:"status"`
}

type UpdateGameInCollectionRequest struct {
	Status        optional.Value[models.CollectionStatus] `json:"status"`
	Condition     optional.Value[models.ItemCondition]    `json:"condition"`
	PurchasePrice optional.Value[*int]                    `json:"purchase_price"`
	Notes         optional.Value[string]                  `json:"notes"`
	SoldPrice     optional.Value[*int]                    `json:"sold_price"`
	PurchasedAt   optional.Value[*time.Time]              `json:"purchased_at"`
}

type CollectionItemResponse struct {
	ID            string                  `json:"id"`
	GameID        string                  `json:"game_id"`
	Status        models.CollectionStatus `json:"status"`
	Condition     models.ItemCondition    `json:"condition"`
	PurchasePrice *int                    `json:"purchase_price,omitempty"`
	SoldPrice     *int                    `json:"sold_price,omitempty"`
	Notes         string                  `json:"notes"`
	PurchasedAt   *time.Time              `json:"purchased_at,omitempty"`
	CreatedAt     time.Time               `json:"created_at"`
	UpdatedAt     time.Time               `json:"updated_at"`
}

func newCollectionItemResponse(item *models.CollectionItem) CollectionItemResponse {
	return CollectionItemResponse{
		ID:            item.ID,
		GameID:        item.GameID,
		Status:        item.Status,
		Condition:     item.Condition,
		PurchasePrice: item.PurchasePrice,
		SoldPrice:     item.SoldPrice,
		Notes:         item.Notes,
		PurchasedAt:   item.PurchasedAt,
		CreatedAt:     item.CreatedAt,
		UpdatedAt:     item.UpdatedAt,
	}
}

func newCollectionItemResponses(items []*models.CollectionItem) []CollectionItemResponse {
	resp := make([]CollectionItemResponse, 0, len(items))
	for _, item := range items {
		resp = append(resp, newCollectionItemResponse(item))
	}

	return resp
}
