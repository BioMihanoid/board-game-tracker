package api

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/handler/api/mocks"
	"board-game-tracker/internal/models"
)

func TestNewRouter(t *testing.T) {
	t.Parallel()

	t.Run("ping", func(t *testing.T) {
		t.Parallel()

		router := NewRouter(Dependencies{
			RequestTimeout:    time.Second,
			GameService:       mocks.NewMockGameService(t),
			CollectionService: mocks.NewMockCollectionService(t),
		})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/ping", nil)

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
		assert.JSONEq(t, `{"status":"ok"}`, rec.Body.String())
	})

	t.Run("mounted routes", func(t *testing.T) {
		t.Parallel()

		games := mocks.NewMockGameService(t)
		games.EXPECT().
			GetAllGames(mock.Anything).
			Return([]*models.Game{{ID: "1", Name: "Catan"}}, nil)
		router := NewRouter(Dependencies{
			RequestTimeout:    time.Second,
			GameService:       games,
			CollectionService: mocks.NewMockCollectionService(t),
		})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/api/v1/games", nil)

		router.ServeHTTP(rec, req)

		var resp []GameResponse
		err := decodeResponse(rec, &resp)

		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, rec.Code)
		require.Len(t, resp, 1)
	})

	t.Run("unknown route", func(t *testing.T) {
		t.Parallel()

		router := NewRouter(Dependencies{
			RequestTimeout:    time.Second,
			GameService:       mocks.NewMockGameService(t),
			CollectionService: mocks.NewMockCollectionService(t),
		})
		rec := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/missing", nil)

		router.ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}
