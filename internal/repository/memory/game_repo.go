package memory

import (
	"context"
	"errors"
	"fmt"
	"strconv"
	"sync"

	"board-game-tracker/internal/apperrors"
	"board-game-tracker/internal/models"
)

var ErrNotFound = apperrors.ErrNotFound

type GameRepository struct {
	m      map[string]*models.Game
	nextID int
	rw     sync.RWMutex
}

func NewGameRepository() *GameRepository {
	copied := make(map[string]*models.Game, len(gamesMap))
	nextID := 0

	for k, v := range gamesMap {
		if v == nil {
			continue
		}

		copied[k] = cloneGame(v)

		if id, err := strconv.Atoi(k); err == nil && id > nextID {
			nextID = id
		}
	}

	return &GameRepository{
		m:      copied,
		nextID: nextID,
	}
}

func (gr *GameRepository) GetGameByID(_ context.Context, id string) (*models.Game, error) {
	gr.rw.RLock()
	defer gr.rw.RUnlock()

	val, ok := gr.m[id]
	if !ok {
		return nil, fmt.Errorf("GetGameByID: %w", ErrNotFound)
	}

	return cloneGame(val), nil
}

func (gr *GameRepository) GetAllGames(_ context.Context) ([]*models.Game, error) {
	gr.rw.RLock()
	defer gr.rw.RUnlock()

	res := make([]*models.Game, 0, len(gr.m))
	for _, v := range gr.m {
		if v.Type == models.GameTypeMain {
			res = append(res, cloneGame(v))
		}
	}

	return res, nil
}

func (gr *GameRepository) GetAdditionalContentByGameBaseID(
	_ context.Context,
	baseID string,
) ([]*models.Game, error) {
	gr.rw.RLock()
	defer gr.rw.RUnlock()

	if target, exists := gr.m[baseID]; exists && target.Type == models.ContentGameTypeAdditional {
		return nil, fmt.Errorf(
			"GetAdditionalContentByGameBaseID: provided id belongs to an expansion, not a base game",
		)
	}

	res := make([]*models.Game, 0)
	for _, v := range gr.m {
		if v.Type == models.ContentGameTypeAdditional &&
			v.BaseGameID != nil &&
			*v.BaseGameID == baseID {
			res = append(res, cloneGame(v))
		}
	}

	return res, nil
}

func (gr *GameRepository) SaveGame(_ context.Context, game *models.Game) (*models.Game, error) {
	if game == nil {
		return nil, errors.New("SaveGame: game is nil")
	}

	gr.rw.Lock()
	defer gr.rw.Unlock()

	if game.ID == "" {
		gr.nextID++
		game.ID = strconv.Itoa(gr.nextID)
	} else if id, err := strconv.Atoi(game.ID); err == nil && id > gr.nextID {
		gr.nextID = id
	}

	clone := cloneGame(game)
	gr.m[clone.ID] = clone

	return cloneGame(clone), nil
}

func (gr *GameRepository) UpdateGame(_ context.Context, game *models.Game) (*models.Game, error) {
	if game == nil {
		return nil, errors.New("UpdateGame: game is nil")
	}

	gr.rw.Lock()
	defer gr.rw.Unlock()

	if _, ok := gr.m[game.ID]; !ok {
		return nil, fmt.Errorf("UpdateGame: %w", ErrNotFound)
	}

	clone := cloneGame(game)
	gr.m[game.ID] = clone

	return cloneGame(clone), nil
}

func (gr *GameRepository) DeleteGame(_ context.Context, id string) error {
	gr.rw.Lock()
	defer gr.rw.Unlock()

	if _, ok := gr.m[id]; !ok {
		return fmt.Errorf("DeleteGame: %w", ErrNotFound)
	}

	delete(gr.m, id)
	return nil
}

func cloneGame(src *models.Game) *models.Game {
	clone := *src

	if src.BaseGameID != nil {
		baseGameID := *src.BaseGameID
		clone.BaseGameID = &baseGameID
	}

	if src.Genres != nil {
		clone.Genres = make([]string, len(src.Genres))
		copy(clone.Genres, src.Genres)
	}

	if src.BestPlayers != nil {
		clone.BestPlayers = make([]int, len(src.BestPlayers))
		copy(clone.BestPlayers, src.BestPlayers)
	}

	return &clone
}
