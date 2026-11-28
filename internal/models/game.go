package models

import "time"

type Game struct {
	ID                 string    `json:"id"`
	BaseGameID         *string   `json:"base_game_id,omitempty"`
	Name               string    `json:"name"`
	OriginalName       string    `json:"original_name"`
	Publisher          string    `json:"publisher"`
	Genres             []string  `json:"genres"`
	Type               GameType  `json:"type"`
	ReleaseYear        int       `json:"release_year"`
	MinPlayers         int       `json:"min_players"`
	MaxPlayers         int       `json:"max_players"`
	BestPlayers        []int     `json:"best_players"`
	MinPlaytimeMinutes int       `json:"min_playtime_minutes"`
	MaxPlaytimeMinutes int       `json:"max_playtime_minutes"`
	Cost               float64   `json:"cost"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}
