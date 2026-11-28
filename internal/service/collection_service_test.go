package service

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/models"
	"board-game-tracker/internal/optional"
	"board-game-tracker/internal/service/mocks"
)

func TestNewCollectionService(t *testing.T) {
	t.Parallel()

	repo := mocks.NewMockCollectionRepository(t)
	gameRepo := mocks.NewMockGameGetter(t)

	svc := NewCollectionService(repo, gameRepo)

	assert.Equal(t, repo, svc.repo)
	assert.Equal(t, gameRepo, svc.gameRepo)
}

func TestCollectionService_AddGameInCollection(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("nil item", func(t *testing.T) {
		t.Parallel()

		svc := NewCollectionService(
			mocks.NewMockCollectionRepository(t),
			mocks.NewMockGameGetter(t),
		)

		item, err := svc.AddGameInCollection(ctx, nil)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("missing ids", func(t *testing.T) {
		t.Parallel()

		svc := NewCollectionService(
			mocks.NewMockCollectionRepository(t),
			mocks.NewMockGameGetter(t),
		)
		input := &models.CollectionItem{UserID: "user"}

		item, err := svc.AddGameInCollection(ctx, input)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("game not found", func(t *testing.T) {
		t.Parallel()

		gameRepo := mocks.NewMockGameGetter(t)
		gameRepo.EXPECT().GetGameByID(ctx, "1").Return(nil, ErrNotFound)
		svc := NewCollectionService(mocks.NewMockCollectionRepository(t), gameRepo)
		input := &models.CollectionItem{UserID: "user", GameID: "1"}

		item, err := svc.AddGameInCollection(ctx, input)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("game repository error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		gameRepo := mocks.NewMockGameGetter(t)
		gameRepo.EXPECT().GetGameByID(ctx, "1").Return(nil, repoErr)
		svc := NewCollectionService(mocks.NewMockCollectionRepository(t), gameRepo)
		input := &models.CollectionItem{UserID: "user", GameID: "1"}

		item, err := svc.AddGameInCollection(ctx, input)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("defaults status and condition", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		gameRepo := mocks.NewMockGameGetter(t)
		gameRepo.EXPECT().GetGameByID(ctx, "1").Return(&models.Game{ID: "1"}, nil)
		repo.EXPECT().
			Create(ctx, mock.MatchedBy(func(item *models.CollectionItem) bool {
				return item.Status == models.StatusOwned &&
					item.Condition == models.ConditionNew &&
					item.ID != "" &&
					!item.CreatedAt.IsZero() &&
					!item.UpdatedAt.IsZero()
			})).
			Return(nil)
		svc := NewCollectionService(repo, gameRepo)
		input := &models.CollectionItem{UserID: "user", GameID: "1"}

		item, err := svc.AddGameInCollection(ctx, input)

		require.NoError(t, err)
		assert.NotNil(t, item)
	})

	t.Run("invalid status", func(t *testing.T) {
		t.Parallel()

		gameRepo := mocks.NewMockGameGetter(t)
		gameRepo.EXPECT().GetGameByID(ctx, "1").Return(&models.Game{ID: "1"}, nil)
		svc := NewCollectionService(mocks.NewMockCollectionRepository(t), gameRepo)
		input := &models.CollectionItem{UserID: "user", GameID: "1", Status: "bad"}

		item, err := svc.AddGameInCollection(ctx, input)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("invalid condition", func(t *testing.T) {
		t.Parallel()

		gameRepo := mocks.NewMockGameGetter(t)
		gameRepo.EXPECT().GetGameByID(ctx, "1").Return(&models.Game{ID: "1"}, nil)
		svc := NewCollectionService(mocks.NewMockCollectionRepository(t), gameRepo)
		input := &models.CollectionItem{UserID: "user", GameID: "1", Condition: "bad"}

		item, err := svc.AddGameInCollection(ctx, input)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("negative purchase price", func(t *testing.T) {
		t.Parallel()

		gameRepo := mocks.NewMockGameGetter(t)
		gameRepo.EXPECT().GetGameByID(ctx, "1").Return(&models.Game{ID: "1"}, nil)
		svc := NewCollectionService(mocks.NewMockCollectionRepository(t), gameRepo)
		input := &models.CollectionItem{UserID: "user", GameID: "1", PurchasePrice: new(-1)}

		item, err := svc.AddGameInCollection(ctx, input)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("negative sold price", func(t *testing.T) {
		t.Parallel()

		gameRepo := mocks.NewMockGameGetter(t)
		gameRepo.EXPECT().GetGameByID(ctx, "1").Return(&models.Game{ID: "1"}, nil)
		svc := NewCollectionService(mocks.NewMockCollectionRepository(t), gameRepo)
		input := &models.CollectionItem{
			UserID:    "user",
			GameID:    "1",
			Status:    models.StatusSold,
			SoldPrice: new(-1),
		}

		item, err := svc.AddGameInCollection(ctx, input)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("sold price without sold status", func(t *testing.T) {
		t.Parallel()

		gameRepo := mocks.NewMockGameGetter(t)
		gameRepo.EXPECT().GetGameByID(ctx, "1").Return(&models.Game{ID: "1"}, nil)
		svc := NewCollectionService(mocks.NewMockCollectionRepository(t), gameRepo)
		input := &models.CollectionItem{UserID: "user", GameID: "1", SoldPrice: new(100)}

		item, err := svc.AddGameInCollection(ctx, input)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		repo := mocks.NewMockCollectionRepository(t)
		gameRepo := mocks.NewMockGameGetter(t)
		gameRepo.EXPECT().GetGameByID(ctx, "1").Return(&models.Game{ID: "1"}, nil)
		repo.EXPECT().Create(ctx, mock.Anything).Return(repoErr)
		svc := NewCollectionService(repo, gameRepo)
		input := &models.CollectionItem{UserID: "user", GameID: "1"}

		item, err := svc.AddGameInCollection(ctx, input)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("success with sold status", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		gameRepo := mocks.NewMockGameGetter(t)
		gameRepo.EXPECT().GetGameByID(ctx, "1").Return(&models.Game{ID: "1"}, nil)
		repo.EXPECT().Create(ctx, mock.Anything).Return(nil)
		svc := NewCollectionService(repo, gameRepo)
		input := &models.CollectionItem{
			UserID:    "user",
			GameID:    "1",
			Status:    models.StatusSold,
			SoldPrice: new(100),
		}

		item, err := svc.AddGameInCollection(ctx, input)

		require.NoError(t, err)
		assert.Equal(t, models.StatusSold, item.Status)
	})
}

func TestCollectionService_GetAllGamesFromCollection(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("nil filter", func(t *testing.T) {
		t.Parallel()

		svc := NewCollectionService(
			mocks.NewMockCollectionRepository(t),
			mocks.NewMockGameGetter(t),
		)

		items, err := svc.GetAllGamesFromCollection(ctx, nil)

		assert.Nil(t, items)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("missing user", func(t *testing.T) {
		t.Parallel()

		svc := NewCollectionService(
			mocks.NewMockCollectionRepository(t),
			mocks.NewMockGameGetter(t),
		)
		filter := &models.CollectionItem{}

		items, err := svc.GetAllGamesFromCollection(ctx, filter)

		assert.Nil(t, items)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("repo error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().List(ctx, mock.Anything).Return(nil, repoErr)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		filter := &models.CollectionItem{UserID: "user"}

		items, err := svc.GetAllGamesFromCollection(ctx, filter)

		assert.Nil(t, items)
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("nil slice becomes empty", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().List(ctx, mock.Anything).Return(nil, nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		filter := &models.CollectionItem{UserID: "user"}

		items, err := svc.GetAllGamesFromCollection(ctx, filter)

		require.NoError(t, err)
		assert.NotNil(t, items)
		assert.Empty(t, items)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		expected := []*models.CollectionItem{{ID: "1"}}
		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().List(ctx, mock.Anything).Return(expected, nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		filter := &models.CollectionItem{UserID: "user"}

		items, err := svc.GetAllGamesFromCollection(ctx, filter)

		require.NoError(t, err)
		assert.Equal(t, expected, items)
	})
}

func TestCollectionService_UpdateGameInCollection(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	existing := func() *models.CollectionItem {
		return &models.CollectionItem{
			ID:            "1",
			UserID:        "user",
			GameID:        "1",
			Status:        models.StatusOwned,
			Condition:     models.ConditionNew,
			PurchasePrice: new(100),
			Notes:         "old",
			CreatedAt:     time.Unix(1, 0),
			UpdatedAt:     time.Unix(1, 0),
		}
	}

	t.Run("nil patch", func(t *testing.T) {
		t.Parallel()

		svc := NewCollectionService(
			mocks.NewMockCollectionRepository(t),
			mocks.NewMockGameGetter(t),
		)

		item, err := svc.UpdateGameInCollection(ctx, nil)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("empty id", func(t *testing.T) {
		t.Parallel()

		svc := NewCollectionService(
			mocks.NewMockCollectionRepository(t),
			mocks.NewMockGameGetter(t),
		)
		patch := &models.CollectionItemPatch{}

		item, err := svc.UpdateGameInCollection(ctx, patch)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(nil, ErrNotFound)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		patch := &models.CollectionItemPatch{ID: "1", UserID: "user"}

		item, err := svc.UpdateGameInCollection(ctx, patch)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(nil, repoErr)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		patch := &models.CollectionItemPatch{ID: "1", UserID: "user"}

		item, err := svc.UpdateGameInCollection(ctx, patch)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("forbidden", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing(), nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		patch := &models.CollectionItemPatch{ID: "1", UserID: "other"}

		item, err := svc.UpdateGameInCollection(ctx, patch)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrForbidden)
	})

	t.Run("applies every field", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing(), nil)
		repo.EXPECT().
			Update(ctx, mock.MatchedBy(func(item *models.CollectionItem) bool {
				return item.Status == models.StatusSold &&
					item.Condition == models.ConditionUsed &&
					item.PurchasePrice != nil && *item.PurchasePrice == 50 &&
					item.SoldPrice != nil && *item.SoldPrice == 70 &&
					item.Notes == "new" &&
					item.PurchasedAt != nil &&
					item.UpdatedAt.After(time.Unix(1, 0))
			})).
			Return(nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		purchasedAt := time.Unix(2, 0)
		patch := &models.CollectionItemPatch{
			ID:            "1",
			UserID:        "user",
			Status:        optional.Of(models.StatusSold),
			Condition:     optional.Of(models.ConditionUsed),
			PurchasePrice: optional.Of(new(50)),
			SoldPrice:     optional.Of(new(70)),
			Notes:         optional.Of("new"),
			PurchasedAt:   optional.Of(&purchasedAt),
		}

		item, err := svc.UpdateGameInCollection(ctx, patch)

		require.NoError(t, err)
		assert.NotNil(t, item)
	})

	t.Run("can clear nullable fields", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing(), nil)
		repo.EXPECT().
			Update(ctx, mock.MatchedBy(func(item *models.CollectionItem) bool {
				return item.PurchasePrice == nil &&
					item.SoldPrice == nil &&
					item.Notes == "" &&
					item.PurchasedAt == nil
			})).
			Return(nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		patch := &models.CollectionItemPatch{
			ID:            "1",
			UserID:        "user",
			PurchasePrice: optional.Of[*int](nil),
			SoldPrice:     optional.Of[*int](nil),
			Notes:         optional.Of(""),
			PurchasedAt:   optional.Of[*time.Time](nil),
		}

		_, err := svc.UpdateGameInCollection(ctx, patch)

		require.NoError(t, err)
	})

	t.Run("invalid status", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing(), nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		patch := &models.CollectionItemPatch{
			ID:     "1",
			UserID: "user",
			Status: optional.Of(models.CollectionStatus("bad")),
		}

		item, err := svc.UpdateGameInCollection(ctx, patch)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("invalid condition", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing(), nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		patch := &models.CollectionItemPatch{
			ID:        "1",
			UserID:    "user",
			Condition: optional.Of(models.ItemCondition("bad")),
		}

		item, err := svc.UpdateGameInCollection(ctx, patch)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("negative purchase price", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing(), nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		patch := &models.CollectionItemPatch{
			ID:            "1",
			UserID:        "user",
			PurchasePrice: optional.Of(new(-1)),
		}

		item, err := svc.UpdateGameInCollection(ctx, patch)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("negative sold price", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing(), nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		patch := &models.CollectionItemPatch{
			ID:        "1",
			UserID:    "user",
			SoldPrice: optional.Of(new(-1)),
		}

		item, err := svc.UpdateGameInCollection(ctx, patch)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("sold price without sold status", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing(), nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		patch := &models.CollectionItemPatch{
			ID:        "1",
			UserID:    "user",
			SoldPrice: optional.Of(new(100)),
		}

		item, err := svc.UpdateGameInCollection(ctx, patch)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("repo update error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing(), nil)
		repo.EXPECT().Update(ctx, mock.Anything).Return(repoErr)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))
		patch := &models.CollectionItemPatch{
			ID:     "1",
			UserID: "user",
			Notes:  optional.Of("new"),
		}

		item, err := svc.UpdateGameInCollection(ctx, patch)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, repoErr)
	})
}

func TestCollectionService_DeleteGameFromCollection(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	existing := &models.CollectionItem{ID: "1", UserID: "user"}

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(nil, ErrNotFound)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))

		err := svc.DeleteGameFromCollection(ctx, "user", "1")

		assert.ErrorIs(t, err, ErrNotFound)
	})

	t.Run("repository error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(nil, repoErr)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))

		err := svc.DeleteGameFromCollection(ctx, "user", "1")

		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("forbidden", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing, nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))

		err := svc.DeleteGameFromCollection(ctx, "other", "1")

		assert.ErrorIs(t, err, ErrForbidden)
	})

	t.Run("delete error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing, nil)
		repo.EXPECT().Delete(ctx, "1").Return(repoErr)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))

		err := svc.DeleteGameFromCollection(ctx, "user", "1")

		assert.ErrorIs(t, err, repoErr)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().GetByID(ctx, "1").Return(existing, nil)
		repo.EXPECT().Delete(ctx, "1").Return(nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))

		err := svc.DeleteGameFromCollection(ctx, "user", "1")

		require.NoError(t, err)
	})
}

func TestCollectionService_DeleteCollection(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("empty user", func(t *testing.T) {
		t.Parallel()

		svc := NewCollectionService(
			mocks.NewMockCollectionRepository(t),
			mocks.NewMockGameGetter(t),
		)

		err := svc.DeleteCollection(ctx, "")

		assert.ErrorIs(t, err, ErrValidation)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().DeleteByUserID(ctx, "user").Return(nil)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))

		err := svc.DeleteCollection(ctx, "user")

		require.NoError(t, err)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		repoErr := errors.New("boom")
		repo := mocks.NewMockCollectionRepository(t)
		repo.EXPECT().DeleteByUserID(ctx, "user").Return(repoErr)
		svc := NewCollectionService(repo, mocks.NewMockGameGetter(t))

		err := svc.DeleteCollection(ctx, "user")

		assert.ErrorIs(t, err, repoErr)
	})
}
