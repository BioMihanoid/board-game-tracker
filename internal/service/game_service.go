package service

import (
	"context"
	"fmt"
	"strings"
	"time"

	"board-game-tracker/internal/models"
)

type GameRepository interface {
	GetGameByID(ctx context.Context, id string) (*models.Game, error)
	GetAllGames(ctx context.Context) ([]*models.Game, error)
	SaveGame(ctx context.Context, game *models.Game) (string, error)
	GetAdditionalContentByGameBaseID(ctx context.Context, id string) ([]*models.Game, error)
	UpdateGame(ctx context.Context, game *models.Game) (*models.Game, error)
	DeleteGame(ctx context.Context, id string) error
}

type GameService struct {
	repo GameRepository
}

func NewGameService(repo GameRepository) *GameService {
	return &GameService{
		repo: repo,
	}
}

func (gs *GameService) AddGame(ctx context.Context, game *models.Game) (*models.Game, error) {
	if game == nil {
		return nil, fmt.Errorf("%w: empty object", ErrValidation)
	}

	if strings.TrimSpace(game.Name) == "" {
		return nil, fmt.Errorf("%w: game name required", ErrValidation)
	}

	if game.Type == "" {
		game.Type = models.GameTypeMain
	}

	if err := gs.validateGame(ctx, game); err != nil {
		return nil, err
	}

	now := time.Now()
	game.CreatedAt = now
	game.UpdatedAt = now

	id, err := gs.repo.SaveGame(ctx, game)
	if err != nil {
		return nil, err
	}

	game.ID = id

	return game, nil
}

func (gs *GameService) GetGameByID(ctx context.Context, id string) (*models.Game, error) {
	return gs.repo.GetGameByID(ctx, id)
}

func (gs *GameService) GetAllGames(ctx context.Context) ([]*models.Game, error) {
	return gs.repo.GetAllGames(ctx)
}

func (gs *GameService) GetAdditionalContentByGameBaseID(
	ctx context.Context,
	id string,
) ([]*models.Game, error) {
	return gs.repo.GetAdditionalContentByGameBaseID(ctx, id)
}

func (gs *GameService) UpdateGame(ctx context.Context, patch *models.GamePatch) (*models.Game, error) {
	if patch == nil || patch.ID == "" {
		return nil, fmt.Errorf("%w: game id required", ErrValidation)
	}

	existing, err := gs.repo.GetGameByID(ctx, patch.ID)
	if err != nil {
		return nil, err
	}

	if patch.Name.Set {
		existing.Name = patch.Name.Value
	}
	if patch.OriginalName.Set {
		existing.OriginalName = patch.OriginalName.Value
	}
	if patch.Publisher.Set {
		existing.Publisher = patch.Publisher.Value
	}
	if patch.Genres.Set {
		existing.Genres = patch.Genres.Value
	}
	if patch.Type.Set {
		existing.Type = patch.Type.Value
	}
	if patch.BaseGameID.Set {
		existing.BaseGameID = patch.BaseGameID.Value
	}
	if patch.ReleaseYear.Set {
		existing.ReleaseYear = patch.ReleaseYear.Value
	}
	if patch.MinPlayers.Set {
		existing.MinPlayers = patch.MinPlayers.Value
	}
	if patch.MaxPlayers.Set {
		existing.MaxPlayers = patch.MaxPlayers.Value
	}
	if patch.BestPlayers.Set {
		existing.BestPlayers = patch.BestPlayers.Value
	}
	if patch.MinPlaytimeMinutes.Set {
		existing.MinPlaytimeMinutes = patch.MinPlaytimeMinutes.Value
	}
	if patch.MaxPlaytimeMinutes.Set {
		existing.MaxPlaytimeMinutes = patch.MaxPlaytimeMinutes.Value
	}
	if patch.Cost.Set {
		existing.Cost = patch.Cost.Value
	}

	if err = gs.validateGame(ctx, existing); err != nil {
		return nil, err
	}

	existing.UpdatedAt = time.Now()

	return gs.repo.UpdateGame(ctx, existing)
}

func (gs *GameService) DeleteGame(ctx context.Context, id string) error {
	return gs.repo.DeleteGame(ctx, id)
}

func (gs *GameService) validateGame(ctx context.Context, game *models.Game) error {
	if !game.Type.IsValid() {
		return fmt.Errorf("%w: incorrect game type %s", ErrValidation, game.Type)
	}

	if game.Cost < 0 {
		return fmt.Errorf("%w: the cost cannot be negative", ErrValidation)
	}

	if game.MinPlayers < 0 || game.MaxPlayers < 0 {
		return fmt.Errorf("%w: the number of players cannot be negative", ErrValidation)
	}

	if game.MinPlayers > 0 && game.MaxPlayers > 0 && game.MinPlayers > game.MaxPlayers {
		return fmt.Errorf(
			"%w: min players (%d) cannot exceed max players (%d)",
			ErrValidation,
			game.MinPlayers,
			game.MaxPlayers,
		)
	}

	if game.MinPlaytimeMinutes < 0 || game.MaxPlaytimeMinutes < 0 {
		return fmt.Errorf("%w: playtime cannot be negative", ErrValidation)
	}

	if game.MinPlaytimeMinutes > 0 &&
		game.MaxPlaytimeMinutes > 0 &&
		game.MinPlaytimeMinutes > game.MaxPlaytimeMinutes {
		return fmt.Errorf(
			"%w: min playtime (%d) cannot exceed max playtime (%d)",
			ErrValidation,
			game.MinPlaytimeMinutes,
			game.MaxPlaytimeMinutes,
		)
	}

	if game.Type == models.GameTypeMain {
		return nil
	}

	if game.BaseGameID == nil || *game.BaseGameID == "" {
		return fmt.Errorf("%w: base_game_id is required for type %s", ErrValidation, game.Type)
	}

	base, err := gs.repo.GetGameByID(ctx, *game.BaseGameID)
	if err != nil {
		return fmt.Errorf("%w: base game %s does not exist", ErrValidation, *game.BaseGameID)
	}

	if base.Type != models.GameTypeMain {
		return fmt.Errorf("%w: base game must be a main game", ErrValidation)
	}

	return nil
}
