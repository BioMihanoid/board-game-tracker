package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/apperrors"
	"board-game-tracker/internal/handler/api/mocks"
	"board-game-tracker/internal/models"
)

func TestCollectionHandler_AddGame(t *testing.T) {
	t.Parallel()

	item := &models.CollectionItem{
		ID:        "item-1",
		UserID:    "test_user_id",
		GameID:    "1",
		Status:    models.StatusOwned,
		Condition: models.ConditionNew,
		CreatedAt: time.Unix(1, 0),
		UpdatedAt: time.Unix(1, 0),
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		svc.EXPECT().
			AddGameInCollection(mock.Anything, mock.MatchedBy(func(got *models.CollectionItem) bool {
				return got.UserID == "test_user_id" &&
					got.GameID == "1" &&
					got.Status == models.StatusOwned &&
					got.Condition == models.ConditionUsed
			})).
			Return(item, nil)
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", `{"game_id":"1","status":"owned","condition":"used"}`)

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		var resp CollectionItemResponse
		err := decodeResponse(rec, &resp)

		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.NotContains(t, rec.Body.String(), "user_id")
		assert.Equal(t, "item-1", resp.ID)
	})

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", `{"game_id":`)

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("validation error", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		svc.EXPECT().
			AddGameInCollection(mock.Anything, mock.Anything).
			Return(nil, apperrors.ErrValidation)
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", `{}`)

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		svc.EXPECT().
			AddGameInCollection(mock.Anything, mock.Anything).
			Return(nil, apperrors.ErrNotFound)
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", `{"game_id":"missing"}`)

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestCollectionHandler_GetAllGames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		svc.EXPECT().
			GetAllGamesFromCollection(mock.Anything, mock.MatchedBy(func(filter *models.CollectionItem) bool {
				return filter.UserID == "test_user_id" && filter.Status == models.StatusSold
			})).
			Return([]*models.CollectionItem{{
				ID:     "item-1",
				UserID: "test_user_id",
				GameID: "1",
				Status: models.StatusSold,
			}}, nil)
		rec := httptest.NewRecorder()
		req := request(http.MethodGet, "/?status=sold", "")

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		var resp []CollectionItemResponse
		err := decodeResponse(rec, &resp)

		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.NotContains(t, rec.Body.String(), "user_id")
		require.Len(t, resp, 1)
		assert.Equal(t, models.StatusSold, resp[0].Status)
	})

	t.Run("invalid status", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		rec := httptest.NewRecorder()
		req := request(http.MethodGet, "/?status=bad", "")

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("service error", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		svc.EXPECT().
			GetAllGamesFromCollection(mock.Anything, mock.Anything).
			Return(nil, assert.AnError)
		rec := httptest.NewRecorder()
		req := request(http.MethodGet, "/", "")

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestCollectionHandler_DeleteCollection(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		svc.EXPECT().DeleteCollection(mock.Anything, "test_user_id").Return(nil)
		rec := httptest.NewRecorder()
		req := request(http.MethodDelete, "/", "")

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		svc.EXPECT().DeleteCollection(mock.Anything, "test_user_id").Return(assert.AnError)
		rec := httptest.NewRecorder()
		req := request(http.MethodDelete, "/", "")

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestCollectionHandler_UpdateGame(t *testing.T) {
	t.Parallel()

	item := &models.CollectionItem{
		ID:     "item-1",
		UserID: "test_user_id",
		GameID: "1",
		Status: models.StatusSold,
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		svc.EXPECT().
			UpdateGameInCollection(mock.Anything, mock.MatchedBy(func(patch *models.CollectionItemPatch) bool {
				return patch.ID == "item-1" &&
					patch.UserID == "test_user_id" &&
					patch.Status.Set && patch.Status.Value == models.StatusSold &&
					patch.Condition.Set && patch.Condition.Value == models.ConditionUsed &&
					patch.PurchasePrice.Set && patch.PurchasePrice.Value == nil &&
					patch.Notes.Set && patch.Notes.Value == "" &&
					patch.SoldPrice.Set && patch.SoldPrice.Value != nil && *patch.SoldPrice.Value == 100 &&
					patch.PurchasedAt.Set && patch.PurchasedAt.Value == nil
			})).
			Return(item, nil)
		rec := httptest.NewRecorder()
		req := request(
			http.MethodPatch,
			"/item-1",
			`{"status":"sold","condition":"used","purchase_price":null,"notes":"","sold_price":100,"purchased_at":null}`,
		)

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		rec := httptest.NewRecorder()
		req := request(http.MethodPatch, "/item-1", `{`)

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("forbidden", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		svc.EXPECT().
			UpdateGameInCollection(mock.Anything, mock.Anything).
			Return(nil, apperrors.ErrForbidden)
		rec := httptest.NewRecorder()
		req := request(http.MethodPatch, "/item-1", `{"notes":"x"}`)

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusForbidden, rec.Code)
	})
}

func TestCollectionHandler_DeleteGame(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		svc.EXPECT().
			DeleteGameFromCollection(mock.Anything, "test_user_id", "item-1").
			Return(nil)
		rec := httptest.NewRecorder()
		req := request(http.MethodDelete, "/item-1", "")

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockCollectionService(t)
		svc.EXPECT().
			DeleteGameFromCollection(mock.Anything, "test_user_id", "item-1").
			Return(apperrors.ErrNotFound)
		rec := httptest.NewRecorder()
		req := request(http.MethodDelete, "/item-1", "")

		NewCollectionHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}
