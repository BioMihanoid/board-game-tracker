package memory

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/apperrors"
	"board-game-tracker/internal/models"
)

func TestNewGameRepository(t *testing.T) {
	t.Parallel()

	repo := NewGameRepository()
	ctx := context.Background()

	all, err := repo.GetAllGames(ctx)
	require.NoError(t, err)
	additional, err := repo.GetAdditionalContentByGameBaseID(ctx, "1")
	require.NoError(t, err)

	saved, err := repo.SaveGame(ctx, &models.Game{Name: "new"})

	require.NoError(t, err)
	require.NotNil(t, saved)
	assert.Len(t, all, 1)
	assert.Len(t, additional, 5)
	assert.Equal(t, "7", saved.ID)
}

func TestGameRepository_GetGameByID(t *testing.T) {
	t.Parallel()

	repo := NewGameRepository()
	ctx := context.Background()

	t.Run("found", func(t *testing.T) {
		t.Parallel()

		id := "1"

		game, err := repo.GetGameByID(ctx, id)

		require.NoError(t, err)
		assert.Equal(t, "Древний ужас", game.Name)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		id := "missing"

		game, err := repo.GetGameByID(ctx, id)

		assert.Nil(t, game)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})
}

func TestGameRepository_GetAllGames(t *testing.T) {
	t.Parallel()

	repo := NewGameRepository()
	ctx := context.Background()

	games, err := repo.GetAllGames(ctx)

	require.NoError(t, err)
	require.Len(t, games, 1)
	assert.Equal(t, models.GameTypeMain, games[0].Type)
}

func TestGameRepository_GetAdditionalContentByGameBaseID(t *testing.T) {
	t.Parallel()

	repo := NewGameRepository()
	ctx := context.Background()

	t.Run("base game", func(t *testing.T) {
		t.Parallel()

		baseID := "1"

		games, err := repo.GetAdditionalContentByGameBaseID(ctx, baseID)

		require.NoError(t, err)
		assert.Len(t, games, 5)
	})

	t.Run("unknown base id", func(t *testing.T) {
		t.Parallel()

		baseID := "missing"

		games, err := repo.GetAdditionalContentByGameBaseID(ctx, baseID)

		require.NoError(t, err)
		assert.Empty(t, games)
	})

	t.Run("id of an expansion is rejected", func(t *testing.T) {
		t.Parallel()

		baseID := "2"

		games, err := repo.GetAdditionalContentByGameBaseID(ctx, baseID)

		assert.Nil(t, games)
		assert.Error(t, err)
	})
}

func TestGameRepository_SaveGame(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("nil game", func(t *testing.T) {
		t.Parallel()

		repo := NewGameRepository()

		saved, err := repo.SaveGame(ctx, nil)

		assert.Nil(t, saved)
		assert.Error(t, err)
	})

	t.Run("auto id", func(t *testing.T) {
		t.Parallel()

		repo := NewGameRepository()
		game := &models.Game{Name: "new"}

		saved, err := repo.SaveGame(ctx, game)

		require.NoError(t, err)
		require.NotNil(t, saved)
		assert.Equal(t, "7", saved.ID)
		assert.Equal(t, "7", game.ID)
	})

	t.Run("provided numeric id advances the counter", func(t *testing.T) {
		t.Parallel()

		repo := NewGameRepository()

		_, err := repo.SaveGame(ctx, &models.Game{ID: "100", Name: "custom"})
		require.NoError(t, err)

		saved, err := repo.SaveGame(ctx, &models.Game{Name: "next"})

		require.NoError(t, err)
		require.NotNil(t, saved)
		assert.Equal(t, "101", saved.ID)
	})

	t.Run("provided non numeric id", func(t *testing.T) {
		t.Parallel()

		repo := NewGameRepository()
		game := &models.Game{ID: "custom", Name: "custom"}

		saved, err := repo.SaveGame(ctx, game)

		require.NoError(t, err)
		require.NotNil(t, saved)
		assert.Equal(t, "custom", saved.ID)
	})
}

func TestGameRepository_UpdateGame(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("nil game", func(t *testing.T) {
		t.Parallel()

		repo := NewGameRepository()

		game, err := repo.UpdateGame(ctx, nil)

		assert.Nil(t, game)
		assert.Error(t, err)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := NewGameRepository()
		game := &models.Game{ID: "missing"}

		updated, err := repo.UpdateGame(ctx, game)

		assert.Nil(t, updated)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := NewGameRepository()
		game := &models.Game{ID: "1", Name: "renamed"}

		updated, err := repo.UpdateGame(ctx, game)

		require.NoError(t, err)

		stored, err := repo.GetGameByID(ctx, "1")

		require.NoError(t, err)
		assert.Equal(t, "renamed", updated.Name)
		assert.Equal(t, "renamed", stored.Name)
	})
}

func TestGameRepository_DeleteGame(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := NewGameRepository()
		id := "missing"

		err := repo.DeleteGame(ctx, id)

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := NewGameRepository()
		id := "1"

		err := repo.DeleteGame(ctx, id)

		require.NoError(t, err)

		_, getErr := repo.GetGameByID(ctx, id)

		assert.ErrorIs(t, getErr, apperrors.ErrNotFound)
	})
}

func TestGameRepository_ReturnsClones(t *testing.T) {
	t.Parallel()

	repo := NewGameRepository()
	ctx := context.Background()
	baseID := "1"
	original := &models.Game{
		ID:          "50",
		Name:        "clone check",
		BaseGameID:  &baseID,
		Genres:      []string{"strategy"},
		BestPlayers: []int{2, 3},
	}

	_, err := repo.SaveGame(ctx, original)
	require.NoError(t, err)

	first, err := repo.GetGameByID(ctx, "50")

	require.NoError(t, err)

	first.Name = "mutated"
	*first.BaseGameID = "mutated"
	first.Genres[0] = "mutated"
	first.BestPlayers[0] = 99

	second, err := repo.GetGameByID(ctx, "50")

	require.NoError(t, err)
	assert.Equal(t, "clone check", second.Name)
	assert.Equal(t, "1", *second.BaseGameID)
	assert.Equal(t, []string{"strategy"}, second.Genres)
	assert.Equal(t, []int{2, 3}, second.BestPlayers)
}

func TestGameRepository_NotFoundIsSharedSentinel(t *testing.T) {
	t.Parallel()

	repo := NewGameRepository()
	ctx := context.Background()
	id := "missing"

	_, err := repo.GetGameByID(ctx, id)

	assert.True(t, errors.Is(err, apperrors.ErrNotFound))
}
