package api

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/apperrors"
	"board-game-tracker/internal/handler/api/mocks"
	"board-game-tracker/internal/models"
)

func request(method, target, body string) *http.Request {
	req := httptest.NewRequest(method, target, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")

	return req
}

func TestGameHandler_Create(t *testing.T) {
	t.Parallel()

	game := &models.Game{
		ID:        "1",
		Name:      "Catan",
		Publisher: "KOSMOS",
		CreatedAt: time.Unix(1, 0),
		UpdatedAt: time.Unix(1, 0),
	}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			AddGame(mock.Anything, mock.MatchedBy(func(g *models.Game) bool {
				return g.Name == "Catan" &&
					g.Publisher == "KOSMOS" &&
					g.MinPlayers == 3 &&
					g.MaxPlayers == 4 &&
					g.Cost == 49.9 &&
					assert.ObjectsAreEqual([]string{"strategy"}, g.Genres)
			})).
			Return(game, nil)
		rec := httptest.NewRecorder()
		req := request(
			http.MethodPost,
			"/",
			`{"name":"Catan","publisher":"KOSMOS","min_players":3,"max_players":4,"cost":49.9,"genres":["strategy"]}`,
		)

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		var resp GameResponse
		err := decodeResponse(rec, &resp)

		require.NoError(t, err)
		assert.Equal(t, http.StatusCreated, rec.Code)
		assert.Equal(t, "1", resp.ID)
		assert.Equal(t, "Catan", resp.Name)
	})

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", `{"name":`)

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("unknown field", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", `{"name":"Catan","unknown":1}`)

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("empty name", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", `{"publisher":"KOSMOS"}`)

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("empty publisher", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", `{"name":"Catan"}`)

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("service validation error", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().AddGame(mock.Anything, mock.Anything).Return(nil, apperrors.ErrValidation)
		rec := httptest.NewRecorder()
		req := request(http.MethodPost, "/", `{"name":"Catan","publisher":"KOSMOS"}`)

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})
}

func TestGameHandler_GetGameByID(t *testing.T) {
	t.Parallel()

	game := &models.Game{ID: "1", Name: "Catan"}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().GetGameByID(mock.Anything, "1").Return(game, nil)
		rec := httptest.NewRecorder()
		req := request(http.MethodGet, "/1", "")

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		var resp GameResponse
		err := decodeResponse(rec, &resp)

		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, rec.Code)
		assert.Equal(t, "Catan", resp.Name)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().GetGameByID(mock.Anything, "missing").Return(nil, apperrors.ErrNotFound)
		rec := httptest.NewRecorder()
		req := request(http.MethodGet, "/missing", "")

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestGameHandler_UpdateGame(t *testing.T) {
	t.Parallel()

	game := &models.Game{ID: "1", Name: "New"}

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			UpdateGame(mock.Anything, mock.MatchedBy(func(patch *models.GamePatch) bool {
				return patch.ID == "1" &&
					patch.Name.Set && patch.Name.Value == "New" &&
					patch.Cost.Set && patch.Cost.Value == 0 &&
					patch.Genres.Set && len(patch.Genres.Value) == 0 &&
					patch.BaseGameID.Set && patch.BaseGameID.Value == nil
			})).
			Return(game, nil)
		rec := httptest.NewRecorder()
		req := request(http.MethodPut, "/1", `{"name":"New","cost":0,"genres":[],"base_game_id":null}`)

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("invalid json", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		rec := httptest.NewRecorder()
		req := request(http.MethodPut, "/1", `{"name":`)

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("validation error", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			UpdateGame(mock.Anything, mock.Anything).
			Return(nil, apperrors.ErrValidation)
		rec := httptest.NewRecorder()
		req := request(http.MethodPut, "/1", `{"name":"New"}`)

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusBadRequest, rec.Code)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			UpdateGame(mock.Anything, mock.Anything).
			Return(nil, apperrors.ErrNotFound)
		rec := httptest.NewRecorder()
		req := request(http.MethodPut, "/missing", `{}`)

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}

func TestGameHandler_GetAllGames(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			GetAllGames(mock.Anything).
			Return([]*models.Game{{ID: "1", Name: "Catan"}}, nil)
		rec := httptest.NewRecorder()
		req := request(http.MethodGet, "/", "")

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		var resp []GameResponse
		err := decodeResponse(rec, &resp)

		require.NoError(t, err)
		assert.Equal(t, http.StatusOK, rec.Code)
		require.Len(t, resp, 1)
		assert.Equal(t, "Catan", resp[0].Name)
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().GetAllGames(mock.Anything).Return(nil, assert.AnError)
		rec := httptest.NewRecorder()
		req := request(http.MethodGet, "/", "")

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusInternalServerError, rec.Code)
	})
}

func TestGameHandler_DeleteGame(t *testing.T) {
	t.Parallel()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().DeleteGame(mock.Anything, "1").Return(nil)
		rec := httptest.NewRecorder()
		req := request(http.MethodDelete, "/1", "")

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusOK, rec.Code)
	})

	t.Run("not found", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().DeleteGame(mock.Anything, "1").Return(apperrors.ErrNotFound)
		rec := httptest.NewRecorder()
		req := request(http.MethodDelete, "/1", "")

		NewGameHandler(svc).Routes().ServeHTTP(rec, req)

		assert.Equal(t, http.StatusNotFound, rec.Code)
	})
}
