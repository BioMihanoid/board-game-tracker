package cli

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"board-game-tracker/internal/handler/cli/mocks"
	"board-game-tracker/internal/models"
)

func newTestHandler(svc GameService, input string) (*Handler, *bytes.Buffer) {
	handler := NewHandler(svc, bufio.NewScanner(strings.NewReader(input)))
	buf := &bytes.Buffer{}
	handler.out = buf

	return handler, buf
}

func TestHandler_PrintGameByID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			GetGameByID(mock.Anything, "1").
			Return(&models.Game{
				ID:        "1",
				Name:      "Catan",
				Type:      models.GameTypeMain,
				Cost:      49.9,
				Publisher: "KOSMOS",
			}, nil)
		handler, out := newTestHandler(svc, "1\n")

		handler.PrintGameByID(ctx)

		output := out.String()
		assert.Contains(t, output, "Catan")
		assert.Contains(t, output, "49.90")
		assert.Contains(t, output, "KOSMOS")
	})

	t.Run("retries on error", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().GetGameByID(mock.Anything, "bad").Return(nil, errors.New("not found")).Once()
		svc.EXPECT().
			GetGameByID(mock.Anything, "1").
			Return(&models.Game{ID: "1", Name: "Catan"}, nil).
			Once()
		handler, out := newTestHandler(svc, "bad\n1\n")

		handler.PrintGameByID(ctx)

		output := out.String()
		assert.Contains(t, output, "отсуствует")
		assert.Contains(t, output, "Catan")
	})
}

func TestHandler_PrintAllGames(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			GetAllGames(mock.Anything).
			Return([]*models.Game{{ID: "1", Name: "Catan", Publisher: "KOSMOS"}}, nil)
		handler, out := newTestHandler(svc, "")

		handler.PrintAllGames(ctx)

		output := out.String()
		assert.Contains(t, output, "ID: 1")
		assert.Contains(t, output, "Catan")
	})

	t.Run("error", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().GetAllGames(mock.Anything).Return(nil, errors.New("boom"))
		handler, out := newTestHandler(svc, "")

		handler.PrintAllGames(ctx)

		assert.Contains(t, out.String(), "Не получилось получить все игры")
	})
}

func TestHandler_PrintAllAdditionalContentByGameID(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("success", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			GetGameByID(mock.Anything, "1").
			Return(&models.Game{ID: "1", Type: models.GameTypeMain}, nil)
		svc.EXPECT().
			GetAdditionalContentByGameBaseID(mock.Anything, "1").
			Return([]*models.Game{{Name: "Exp", Cost: 10, Publisher: "Hobby Games"}}, nil)
		handler, out := newTestHandler(svc, "1\n")

		handler.PrintAllAdditionalContentByGameID(ctx)

		output := out.String()
		assert.Contains(t, output, "Exp")
		assert.Contains(t, output, "Hobby Games")
	})

	t.Run("game retries then service error", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().GetGameByID(mock.Anything, "bad").Return(nil, errors.New("not found")).Once()
		svc.EXPECT().
			GetGameByID(mock.Anything, "1").
			Return(&models.Game{ID: "1"}, nil).
			Once()
		svc.EXPECT().
			GetAdditionalContentByGameBaseID(mock.Anything, "1").
			Return(nil, errors.New("boom"))
		handler, out := newTestHandler(svc, "bad\n1\n")

		handler.PrintAllAdditionalContentByGameID(ctx)

		output := out.String()
		assert.Contains(t, output, "отсуствует")
		assert.Contains(t, output, "Не получилось получить дополнения игры")
	})
}

func TestHandler_AddGame(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("main game", func(t *testing.T) {
		t.Parallel()

		created := &models.Game{ID: "1"}
		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			AddGame(mock.Anything, mock.MatchedBy(func(game *models.Game) bool {
				return game.Type == models.GameTypeMain &&
					game.Name == "Catan" &&
					game.Cost == 49.9 &&
					game.Publisher == "KOSMOS"
			})).
			Return(created, nil)
		handler, _ := newTestHandler(svc, "1\nCatan\n49.9\nKOSMOS\n")

		id, err := handler.AddGame(ctx)

		require.NoError(t, err)
		assert.Equal(t, created.ID, id)
	})

	t.Run("expansion uses base game", func(t *testing.T) {
		t.Parallel()

		created := &models.Game{ID: "2"}
		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			GetGameByID(mock.Anything, "1").
			Return(&models.Game{ID: "1", Name: "Base", Publisher: "Publisher"}, nil)
		svc.EXPECT().
			AddGame(mock.Anything, mock.MatchedBy(func(game *models.Game) bool {
				return game.Type == models.ContentGameTypeAdditional &&
					game.BaseGameID != nil && *game.BaseGameID == "1" &&
					game.Name == "Base. Exp" &&
					game.Cost == 10 &&
					game.Publisher == "Publisher"
			})).
			Return(created, nil)
		handler, _ := newTestHandler(svc, "2\n1\nExp\n10\n")

		id, err := handler.AddGame(ctx)

		require.NoError(t, err)
		assert.Equal(t, created.ID, id)
	})

	t.Run("promo uses base game", func(t *testing.T) {
		t.Parallel()

		created := &models.Game{ID: "3"}
		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			GetGameByID(mock.Anything, "1").
			Return(&models.Game{ID: "1", Name: "Base", Publisher: "Publisher"}, nil)
		svc.EXPECT().
			AddGame(mock.Anything, mock.MatchedBy(func(game *models.Game) bool {
				return game.Type == models.GameTypePromo && game.Name == "Base. Promo"
			})).
			Return(created, nil)
		handler, _ := newTestHandler(svc, "3\n1\nPromo\n5\n")

		id, err := handler.AddGame(ctx)

		require.NoError(t, err)
		assert.Equal(t, created.ID, id)
	})

	t.Run("invalid type choice is retried", func(t *testing.T) {
		t.Parallel()

		created := &models.Game{ID: "1"}
		svc := mocks.NewMockGameService(t)
		svc.EXPECT().AddGame(mock.Anything, mock.Anything).Return(created, nil)
		handler, out := newTestHandler(svc, "9\n1\nCatan\n1\nPublisher\n")

		id, err := handler.AddGame(ctx)

		require.NoError(t, err)
		assert.Equal(t, created.ID, id)
		assert.Contains(t, out.String(), "Выбран не существующий тип игры")
	})

	t.Run("base game id is retried", func(t *testing.T) {
		t.Parallel()

		created := &models.Game{ID: "2"}
		svc := mocks.NewMockGameService(t)
		svc.EXPECT().GetGameByID(mock.Anything, "missing").Return(nil, errors.New("not found")).Once()
		svc.EXPECT().
			GetGameByID(mock.Anything, "1").
			Return(&models.Game{ID: "1", Name: "Base"}, nil).
			Once()
		svc.EXPECT().AddGame(mock.Anything, mock.Anything).Return(created, nil)
		handler, out := newTestHandler(svc, "2\nmissing\n1\nExp\n10\n")

		id, err := handler.AddGame(ctx)

		require.NoError(t, err)
		assert.Equal(t, created.ID, id)
		assert.Contains(t, out.String(), "отсуствует")
	})

	t.Run("service error is returned", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().AddGame(mock.Anything, mock.Anything).Return(nil, errors.New("boom"))
		handler, _ := newTestHandler(svc, "1\nCatan\n1\nPublisher\n")

		_, err := handler.AddGame(ctx)

		assert.Error(t, err)
	})
}

func TestHandler_InputValidation(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("string empty input is retried", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			AddGame(mock.Anything, mock.MatchedBy(func(game *models.Game) bool {
				return game.Name == "Catan"
			})).
			Return(&models.Game{ID: "1"}, nil)
		handler, out := newTestHandler(svc, "1\n\nCatan\n1\nPublisher\n")

		_, err := handler.AddGame(ctx)

		require.NoError(t, err)
		assert.Contains(t, out.String(), "Пустой ввод")
	})

	t.Run("float invalid, empty, negative, NaN are retried", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			AddGame(mock.Anything, mock.MatchedBy(func(game *models.Game) bool {
				return game.Cost == 10
			})).
			Return(&models.Game{ID: "1"}, nil)
		handler, out := newTestHandler(svc, "1\nCatan\nabc\n\n-1\nNaN\n10\nPublisher\n")

		_, err := handler.AddGame(ctx)

		require.NoError(t, err)
		output := out.String()
		assert.Contains(t, output, "ошибка конвертации")
		assert.Contains(t, output, "Пустой ввод")
		assert.Contains(t, output, "не может быть отрицательным")
		assert.Contains(t, output, "NaN")
	})

	t.Run("int invalid, empty, negative are retried", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().AddGame(mock.Anything, mock.Anything).Return(&models.Game{ID: "2"}, nil)
		handler, out := newTestHandler(svc, "abc\n\n-1\n1\nCatan\n1\nPublisher\n")

		_, err := handler.AddGame(ctx)

		require.NoError(t, err)
		output := out.String()
		assert.Contains(t, output, "ошибка конвертации")
		assert.Contains(t, output, "не может быть отрицательным")
	})

	t.Run("infinity is rejected", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().AddGame(mock.Anything, mock.Anything).Return(&models.Game{ID: "2"}, nil)
		handler, out := newTestHandler(svc, "1\nCatan\nInf\n1\nPublisher\n")

		_, err := handler.AddGame(ctx)

		require.NoError(t, err)
		assert.Contains(t, out.String(), "Некорректный ввод")
	})
}

func TestHandler_InputClosed(t *testing.T) {
	t.Parallel()

	ctx := context.Background()

	t.Run("print game by id", func(t *testing.T) {
		t.Parallel()

		handler, out := newTestHandler(mocks.NewMockGameService(t), "")

		handler.PrintGameByID(ctx)

		assert.Contains(t, out.String(), "Произошла ошибка")
	})

	t.Run("print additional content", func(t *testing.T) {
		t.Parallel()

		handler, out := newTestHandler(mocks.NewMockGameService(t), "")

		handler.PrintAllAdditionalContentByGameID(ctx)

		assert.Contains(t, out.String(), "Произошла ошибка")
	})

	t.Run("add game before type", func(t *testing.T) {
		t.Parallel()

		handler, _ := newTestHandler(mocks.NewMockGameService(t), "")

		_, err := handler.AddGame(ctx)

		assert.ErrorIs(t, err, errInputClosed)
	})

	t.Run("add game before name", func(t *testing.T) {
		t.Parallel()

		handler, _ := newTestHandler(mocks.NewMockGameService(t), "1\n")

		_, err := handler.AddGame(ctx)

		assert.ErrorIs(t, err, errInputClosed)
	})

	t.Run("add game before cost", func(t *testing.T) {
		t.Parallel()

		handler, _ := newTestHandler(mocks.NewMockGameService(t), "1\nCatan\n")

		_, err := handler.AddGame(ctx)

		assert.ErrorIs(t, err, errInputClosed)
	})

	t.Run("add game before publisher", func(t *testing.T) {
		t.Parallel()

		handler, _ := newTestHandler(mocks.NewMockGameService(t), "1\nCatan\n10\n")

		_, err := handler.AddGame(ctx)

		assert.ErrorIs(t, err, errInputClosed)
	})

	t.Run("add expansion before base game", func(t *testing.T) {
		t.Parallel()

		handler, _ := newTestHandler(mocks.NewMockGameService(t), "2\n")

		_, err := handler.AddGame(ctx)

		assert.ErrorIs(t, err, errInputClosed)
	})

	t.Run("add expansion after base game", func(t *testing.T) {
		t.Parallel()

		svc := mocks.NewMockGameService(t)
		svc.EXPECT().
			GetGameByID(mock.Anything, "1").
			Return(&models.Game{ID: "1", Name: "Base"}, nil)
		handler, _ := newTestHandler(svc, "2\n1\n")

		_, err := handler.AddGame(ctx)

		assert.ErrorIs(t, err, errInputClosed)
	})
}
