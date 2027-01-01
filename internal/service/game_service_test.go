package service

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/models"
	"board-game-tracker/internal/optional"
	"board-game-tracker/internal/service/mocks"
)

func TestNewGameService(t *testing.T) {
	t.Parallel()

	t.Run("nil repository", func(t *testing.T) {
		t.Parallel()

		var repo GameRepository

		svc := NewGameService(repo)

		assert.Equal(t, &GameService{repo: nil}, svc)
	})

	t.Run("real repository", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockGameRepository(t)

		svc := NewGameService(repo)

		assert.Equal(t, &GameService{repo: repo}, svc)
	})
}

func TestGameService_AddGame(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("nil game", func(t *testing.T) {
		t.Parallel()

		svc := NewGameService(mocks.NewMockGameRepository(t))

		game, err := svc.AddGame(ctx, nil)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("empty name", func(t *testing.T) {
		t.Parallel()

		svc := NewGameService(mocks.NewMockGameRepository(t))
		input := &models.Game{Name: "   "}

		game, err := svc.AddGame(ctx, input)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("defaults type and sets timestamps", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().
			SaveGame(ctx, mock.MatchedBy(func(game *models.Game) bool {
				return game.Type == models.GameTypeMain &&
					!game.CreatedAt.IsZero() &&
					!game.UpdatedAt.IsZero()
			})).
			Return(&models.Game{
				ID:        "1",
				Name:      "Catan",
				Type:      models.GameTypeMain,
				CreatedAt: time.Unix(1, 0),
				UpdatedAt: time.Unix(1, 0),
			}, nil)
		svc := NewGameService(repo)
		input := &models.Game{Name: "Catan"}

		game, err := svc.AddGame(ctx, input)

		require.NoError(t, err)
		require.NotNil(t, game)
		assert.Equal(t, "1", game.ID)
		assert.Equal(t, models.GameTypeMain, game.Type)
		assert.False(t, game.CreatedAt.IsZero())
		assert.False(t, game.UpdatedAt.IsZero())
	})

	t.Run("invalid type", func(t *testing.T) {
		t.Parallel()

		svc := NewGameService(mocks.NewMockGameRepository(t))
		input := &models.Game{Name: "Catan", Type: "unknown"}

		game, err := svc.AddGame(ctx, input)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("negative cost", func(t *testing.T) {
		t.Parallel()

		svc := NewGameService(mocks.NewMockGameRepository(t))
		input := &models.Game{Name: "Catan", Cost: -1}

		game, err := svc.AddGame(ctx, input)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("negative players", func(t *testing.T) {
		t.Parallel()

		svc := NewGameService(mocks.NewMockGameRepository(t))
		input := &models.Game{Name: "Catan", MinPlayers: -1}

		game, err := svc.AddGame(ctx, input)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("min players greater than max", func(t *testing.T) {
		t.Parallel()

		svc := NewGameService(mocks.NewMockGameRepository(t))
		input := &models.Game{Name: "Catan", MinPlayers: 5, MaxPlayers: 2}

		game, err := svc.AddGame(ctx, input)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("negative playtime", func(t *testing.T) {
		t.Parallel()

		svc := NewGameService(mocks.NewMockGameRepository(t))
		input := &models.Game{Name: "Catan", MaxPlaytimeMinutes: -1}

		game, err := svc.AddGame(ctx, input)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("min playtime greater than max", func(t *testing.T) {
		t.Parallel()

		svc := NewGameService(mocks.NewMockGameRepository(t))
		input := &models.Game{Name: "Catan", MinPlaytimeMinutes: 90, MaxPlaytimeMinutes: 30}

		game, err := svc.AddGame(ctx, input)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("expansion without base game", func(t *testing.T) {
		t.Parallel()

		svc := NewGameService(mocks.NewMockGameRepository(t))
		input := &models.Game{Name: "Exp", Type: models.ContentGameTypeAdditional}

		game, err := svc.AddGame(ctx, input)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("expansion with missing base game", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetGameByID(ctx, "42").Return(nil, ErrNotFound)
		svc := NewGameService(repo)
		input := &models.Game{
			Name:       "Exp",
			Type:       models.ContentGameTypeAdditional,
			BaseGameID: new("42"),
		}

		game, err := svc.AddGame(ctx, input)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("base game must be a main game", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().
			GetGameByID(ctx, "2").
			Return(&models.Game{ID: "2", Type: models.ContentGameTypeAdditional}, nil)
		svc := NewGameService(repo)
		input := &models.Game{
			Name:       "Exp",
			Type:       models.ContentGameTypeAdditional,
			BaseGameID: new("2"),
		}

		game, err := svc.AddGame(ctx, input)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().SaveGame(ctx, mock.Anything).Return(nil, repoErr)
		svc := NewGameService(repo)
		input := &models.Game{Name: "Catan"}

		game, err := svc.AddGame(ctx, input)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("expansion with valid base game", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().
			GetGameByID(ctx, "1").
			Return(&models.Game{ID: "1", Type: models.GameTypeMain}, nil)
		repo.EXPECT().SaveGame(ctx, mock.Anything).Return(&models.Game{ID: "2"}, nil)
		svc := NewGameService(repo)
		input := &models.Game{
			Name:       "Exp",
			Type:       models.ContentGameTypeAdditional,
			BaseGameID: new("1"),
		}

		game, err := svc.AddGame(ctx, input)

		require.NoError(t, err)
		require.NotNil(t, game)
		assert.Equal(t, "2", game.ID)
	})
}

func TestGameService_GetGameByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		expected := &models.Game{ID: "1", Name: "Catan"}
		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetGameByID(ctx, "1").Return(expected, nil)
		svc := NewGameService(repo)

		game, err := svc.GetGameByID(ctx, "1")

		require.NoError(t, err)
		assert.Equal(t, expected, game)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		repoErr := fmt.Errorf("error")
		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetGameByID(ctx, "1").Return(nil, repoErr)
		svc := NewGameService(repo)

		game, err := svc.GetGameByID(ctx, "1")

		assert.Nil(t, game)
		assert.Error(t, err)
	})
}

func TestGameService_GetAllGames(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		expected := []*models.Game{{ID: "1"}}
		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetAllGames(ctx).Return(expected, nil)
		svc := NewGameService(repo)

		games, err := svc.GetAllGames(ctx)

		require.NoError(t, err)
		assert.Equal(t, expected, games)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		repoErr := fmt.Errorf("error")
		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetAllGames(ctx).Return(nil, repoErr)
		svc := NewGameService(repo)

		games, err := svc.GetAllGames(ctx)

		assert.Nil(t, games)
		assert.Error(t, err)
	})
}

func TestGameService_GetAdditionalContentByGameBaseID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		expected := []*models.Game{{ID: "2"}}
		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetAdditionalContentByGameBaseID(ctx, "1").Return(expected, nil)
		svc := NewGameService(repo)

		games, err := svc.GetAdditionalContentByGameBaseID(ctx, "1")

		require.NoError(t, err)
		assert.Equal(t, expected, games)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		repoErr := fmt.Errorf("error")
		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetAdditionalContentByGameBaseID(ctx, "1").Return(nil, repoErr)
		svc := NewGameService(repo)

		games, err := svc.GetAdditionalContentByGameBaseID(ctx, "1")

		assert.Nil(t, games)
		assert.Error(t, err)
	})
}

func TestGameService_UpdateGame(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	existing := func() *models.Game {
		base := "1"

		return &models.Game{
			ID:                 "10",
			Name:               "Old",
			OriginalName:       "Old original",
			Publisher:          "Publisher",
			Genres:             []string{"strategy"},
			Type:               models.GameTypeMain,
			BaseGameID:         &base,
			ReleaseYear:        2000,
			MinPlayers:         1,
			MaxPlayers:         4,
			BestPlayers:        []int{3},
			MinPlaytimeMinutes: 30,
			MaxPlaytimeMinutes: 60,
			Cost:               10,
			CreatedAt:          time.Unix(1, 0),
			UpdatedAt:          time.Unix(1, 0),
		}
	}

	t.Run("nil patch", func(t *testing.T) {
		t.Parallel()

		svc := NewGameService(mocks.NewMockGameRepository(t))

		game, err := svc.UpdateGame(ctx, nil)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("empty id", func(t *testing.T) {
		t.Parallel()

		svc := NewGameService(mocks.NewMockGameRepository(t))
		patch := &models.GamePatch{}

		game, err := svc.UpdateGame(ctx, patch)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("get error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetGameByID(ctx, "10").Return(nil, repoErr)
		svc := NewGameService(repo)
		patch := &models.GamePatch{ID: "10"}

		game, err := svc.UpdateGame(ctx, patch)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("applies every field", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetGameByID(ctx, "10").Return(existing(), nil)
		repo.EXPECT().
			UpdateGame(ctx, mock.MatchedBy(func(game *models.Game) bool {
				return game.Name == "New" &&
					game.OriginalName == "New original" &&
					game.Publisher == "New publisher" &&
					assert.ObjectsAreEqual([]string{"coop"}, game.Genres) &&
					game.Type == models.GameTypeMain &&
					game.ReleaseYear == 2020 &&
					game.MinPlayers == 2 &&
					game.MaxPlayers == 6 &&
					assert.ObjectsAreEqual([]int{4}, game.BestPlayers) &&
					game.MinPlaytimeMinutes == 45 &&
					game.MaxPlaytimeMinutes == 90 &&
					game.Cost == 25 &&
					game.UpdatedAt.After(time.Unix(1, 0))
			})).
			Return(existing(), nil)
		svc := NewGameService(repo)
		patch := &models.GamePatch{
			ID:                 "10",
			Name:               optional.Of("New"),
			OriginalName:       optional.Of("New original"),
			Publisher:          optional.Of("New publisher"),
			Genres:             optional.Of([]string{"coop"}),
			Type:               optional.Of(models.GameTypeMain),
			ReleaseYear:        optional.Of(2020),
			MinPlayers:         optional.Of(2),
			MaxPlayers:         optional.Of(6),
			BestPlayers:        optional.Of([]int{4}),
			MinPlaytimeMinutes: optional.Of(45),
			MaxPlaytimeMinutes: optional.Of(90),
			Cost:               optional.Of(25.0),
			BaseGameID:         optional.Of[*string](nil),
		}

		game, err := svc.UpdateGame(ctx, patch)

		require.NoError(t, err)
		assert.NotNil(t, game)
	})

	t.Run("can set zero values and clear base game", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetGameByID(ctx, "10").Return(existing(), nil)
		repo.EXPECT().
			UpdateGame(ctx, mock.MatchedBy(func(game *models.Game) bool {
				return game.Cost == 0 &&
					len(game.Genres) == 0 &&
					len(game.BestPlayers) == 0 &&
					game.ReleaseYear == 0 &&
					game.BaseGameID == nil
			})).
			Return(existing(), nil)
		svc := NewGameService(repo)
		patch := &models.GamePatch{
			ID:          "10",
			Genres:      optional.Of([]string{}),
			BestPlayers: optional.Of([]int{}),
			ReleaseYear: optional.Of(0),
			Cost:        optional.Of(0.0),
			BaseGameID:  optional.Of[*string](nil),
		}

		_, err := svc.UpdateGame(ctx, patch)

		require.NoError(t, err)
	})

	t.Run("invalid type", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetGameByID(ctx, "10").Return(existing(), nil)
		svc := NewGameService(repo)
		patch := &models.GamePatch{ID: "10", Type: optional.Of(models.GameType("bad"))}

		game, err := svc.UpdateGame(ctx, patch)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("invalid range after merge", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetGameByID(ctx, "10").Return(existing(), nil)
		svc := NewGameService(repo)
		patch := &models.GamePatch{ID: "10", MinPlayers: optional.Of(10)}

		game, err := svc.UpdateGame(ctx, patch)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("becoming an expansion requires a base game", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetGameByID(ctx, "10").Return(existing(), nil)
		svc := NewGameService(repo)
		patch := &models.GamePatch{
			ID:         "10",
			Type:       optional.Of(models.ContentGameTypeAdditional),
			BaseGameID: optional.Of[*string](nil),
		}

		game, err := svc.UpdateGame(ctx, patch)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("expansion with valid base game", func(t *testing.T) {
		t.Parallel()

		game := existing()
		game.Type = models.ContentGameTypeAdditional
		game.BaseGameID = nil
		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetGameByID(ctx, "10").Return(game, nil)
		repo.EXPECT().
			GetGameByID(ctx, "1").
			Return(&models.Game{ID: "1", Type: models.GameTypeMain}, nil)
		repo.EXPECT().UpdateGame(ctx, mock.Anything).Return(game, nil)
		svc := NewGameService(repo)
		patch := &models.GamePatch{ID: "10", BaseGameID: optional.Of(new("1"))}

		_, err := svc.UpdateGame(ctx, patch)

		require.NoError(t, err)
	})

	t.Run("update repo error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().GetGameByID(ctx, "10").Return(existing(), nil)
		repo.EXPECT().UpdateGame(ctx, mock.Anything).Return(nil, repoErr)
		svc := NewGameService(repo)
		patch := &models.GamePatch{ID: "10", Name: optional.Of("New")}

		game, err := svc.UpdateGame(ctx, patch)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, repoErr)
	})
}

func TestGameService_DeleteGame(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().DeleteGame(ctx, "1").Return(nil)
		svc := NewGameService(repo)

		err := svc.DeleteGame(ctx, "1")

		assert.NoError(t, err)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		repo := mocks.NewMockGameRepository(t)
		repo.EXPECT().DeleteGame(ctx, "1").Return(repoErr)
		svc := NewGameService(repo)

		err := svc.DeleteGame(ctx, "1")

		assert.ErrorIs(t, err, repoErr)
	})
}
