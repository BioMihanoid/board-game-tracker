package memory

import (
	"context"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/apperrors"
	"board-game-tracker/internal/models"
)

func newItem(id, userID string) *models.CollectionItem {
	return &models.CollectionItem{
		ID:     id,
		UserID: userID,
		GameID: "1",
		Status: models.StatusOwned,
	}
}

func TestCollectionRepository_Create(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("nil item", func(t *testing.T) {
		t.Parallel()

		repo := NewCollectionRepository()

		err := repo.Create(ctx, nil)

		assert.Error(t, err)
	})

	t.Run("empty id", func(t *testing.T) {
		t.Parallel()

		repo := NewCollectionRepository()
		item := &models.CollectionItem{}

		err := repo.Create(ctx, item)

		assert.Error(t, err)
	})

	t.Run("duplicate", func(t *testing.T) {
		t.Parallel()

		repo := NewCollectionRepository()
		item := newItem("1", "user")

		err := repo.Create(ctx, item)

		require.NoError(t, err)

		duplicateErr := repo.Create(ctx, newItem("1", "user"))

		assert.Error(t, duplicateErr)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := NewCollectionRepository()
		item := newItem("1", "user")

		err := repo.Create(ctx, item)

		require.NoError(t, err)

		got, getErr := repo.GetByID(ctx, "1")

		require.NoError(t, getErr)
		assert.Equal(t, "user", got.UserID)
	})
}

func TestCollectionRepository_GetByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := NewCollectionRepository()
	require.NoError(t, repo.Create(ctx, newItem("1", "user")))

	t.Run("found", func(t *testing.T) {
		t.Parallel()

		id := "1"

		item, err := repo.GetByID(ctx, id)

		require.NoError(t, err)
		assert.Equal(t, "1", item.ID)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		id := "missing"

		item, err := repo.GetByID(ctx, id)

		assert.Nil(t, item)
		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})
}

func TestCollectionRepository_List(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := NewCollectionRepository()
	first := newItem("1", "user-1")
	second := newItem("2", "user-1")
	second.Status = models.StatusSold
	third := newItem("3", "user-2")
	third.GameID = "2"

	require.NoError(t, repo.Create(ctx, first))
	require.NoError(t, repo.Create(ctx, second))
	require.NoError(t, repo.Create(ctx, third))

	t.Run("nil filter returns all", func(t *testing.T) {
		t.Parallel()

		items, err := repo.List(ctx, nil)

		require.NoError(t, err)
		assert.Len(t, items, 3)
	})

	t.Run("by user", func(t *testing.T) {
		t.Parallel()

		filter := &models.CollectionItem{UserID: "user-1"}

		items, err := repo.List(ctx, filter)

		require.NoError(t, err)
		assert.Len(t, items, 2)
	})

	t.Run("by game", func(t *testing.T) {
		t.Parallel()

		filter := &models.CollectionItem{GameID: "2"}

		items, err := repo.List(ctx, filter)

		require.NoError(t, err)
		require.Len(t, items, 1)
		assert.Equal(t, "3", items[0].ID)
	})

	t.Run("by status", func(t *testing.T) {
		t.Parallel()

		filter := &models.CollectionItem{Status: models.StatusSold}

		items, err := repo.List(ctx, filter)

		require.NoError(t, err)
		require.Len(t, items, 1)
		assert.Equal(t, "2", items[0].ID)
	})

	t.Run("combined filter", func(t *testing.T) {
		t.Parallel()

		filter := &models.CollectionItem{UserID: "user-1", Status: models.StatusSold}

		items, err := repo.List(ctx, filter)

		require.NoError(t, err)
		require.Len(t, items, 1)
		assert.Equal(t, "2", items[0].ID)
	})
}

func TestCollectionRepository_Update(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("nil item", func(t *testing.T) {
		t.Parallel()

		repo := NewCollectionRepository()

		err := repo.Update(ctx, nil)

		assert.Error(t, err)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := NewCollectionRepository()
		item := newItem("missing", "user")

		err := repo.Update(ctx, item)

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := NewCollectionRepository()
		require.NoError(t, repo.Create(ctx, newItem("1", "user")))
		updated := newItem("1", "user")
		updated.Status = models.StatusSold

		err := repo.Update(ctx, updated)

		require.NoError(t, err)

		item, getErr := repo.GetByID(ctx, "1")

		require.NoError(t, getErr)
		assert.Equal(t, models.StatusSold, item.Status)
	})
}

func TestCollectionRepository_Delete(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		repo := NewCollectionRepository()

		err := repo.Delete(ctx, "missing")

		assert.ErrorIs(t, err, apperrors.ErrNotFound)
	})

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		repo := NewCollectionRepository()
		require.NoError(t, repo.Create(ctx, newItem("1", "user")))

		err := repo.Delete(ctx, "1")

		require.NoError(t, err)

		_, getErr := repo.GetByID(ctx, "1")

		assert.ErrorIs(t, getErr, apperrors.ErrNotFound)
	})
}

func TestCollectionRepository_DeleteByUserID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := NewCollectionRepository()
	require.NoError(t, repo.Create(ctx, newItem("1", "user-1")))
	require.NoError(t, repo.Create(ctx, newItem("2", "user-1")))
	require.NoError(t, repo.Create(ctx, newItem("3", "user-2")))

	err := repo.DeleteByUserID(ctx, "user-1")

	require.NoError(t, err)

	items, listErr := repo.List(ctx, nil)

	require.NoError(t, listErr)
	require.Len(t, items, 1)
	assert.Equal(t, "3", items[0].ID)
}

func TestCollectionRepository_ReturnsClones(t *testing.T) {
	t.Parallel()

	ctx := context.Background()
	repo := NewCollectionRepository()
	purchase := 100
	sold := 200
	purchasedAt := time.Now()
	item := newItem("1", "user")
	item.PurchasePrice = &purchase
	item.SoldPrice = &sold
	item.PurchasedAt = &purchasedAt

	require.NoError(t, repo.Create(ctx, item))

	first, err := repo.GetByID(ctx, "1")

	require.NoError(t, err)

	*first.PurchasePrice = 1
	*first.SoldPrice = 2
	*first.PurchasedAt = time.Time{}

	second, err := repo.GetByID(ctx, "1")

	require.NoError(t, err)
	assert.Equal(t, 100, *second.PurchasePrice)
	assert.Equal(t, 200, *second.SoldPrice)
	assert.Equal(t, purchasedAt, *second.PurchasedAt)
}
