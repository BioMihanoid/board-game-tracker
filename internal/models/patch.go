package models

import (
	"time"

	"board-game-tracker/internal/optional"
)

// GamePatch describes a partial update of a game.
// Every field is optional: only explicitly provided fields are applied.
type GamePatch struct {
	ID                 string
	Name               optional.Value[string]
	OriginalName       optional.Value[string]
	Publisher          optional.Value[string]
	Genres             optional.Value[[]string]
	Type               optional.Value[GameType]
	BaseGameID         optional.Value[*string]
	ReleaseYear        optional.Value[int]
	MinPlayers         optional.Value[int]
	MaxPlayers         optional.Value[int]
	BestPlayers        optional.Value[[]int]
	MinPlaytimeMinutes optional.Value[int]
	MaxPlaytimeMinutes optional.Value[int]
	Cost               optional.Value[float64]
}

// CollectionItemPatch describes a partial update of a collection item.
type CollectionItemPatch struct {
	ID            string
	UserID        string
	Status        optional.Value[CollectionStatus]
	Condition     optional.Value[ItemCondition]
	PurchasePrice optional.Value[*int]
	SoldPrice     optional.Value[*int]
	Notes         optional.Value[string]
	PurchasedAt   optional.Value[*time.Time]
}
