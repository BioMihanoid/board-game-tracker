package cli

import (
	"bufio"
	"context"
	"errors"
	"fmt"
	"io"
	"math"
	"os"
	"strconv"
	"strings"

	"board-game-tracker/internal/models"
)

var errInputClosed = errors.New("input closed")

type GameService interface {
	GetGameByID(ctx context.Context, id string) (*models.Game, error)
	GetAllGames(ctx context.Context) ([]*models.Game, error)
	AddGame(ctx context.Context, game *models.Game) (*models.Game, error)
	GetAdditionalContentByGameBaseID(ctx context.Context, id string) ([]*models.Game, error)
}

type Handler struct {
	gameService GameService
	scanner     *bufio.Scanner
	out         io.Writer
	stop        bool
}

func NewHandler(gameService GameService, scanner *bufio.Scanner) *Handler {
	return &Handler{
		gameService: gameService,
		scanner:     scanner,
		out:         os.Stdout,
	}
}

func (h *Handler) PrintGameByID(ctx context.Context) {
	var (
		id   string
		game *models.Game
		err  error
	)
	for {
		id = h.getStringValue("id")
		if h.stop {
			return
		}

		game, err = h.gameService.GetGameByID(ctx, id)
		if err != nil {
			h.printf("Игра с таким id отсуствует, попробуйте ещё раз\n\n")
			continue
		}

		break
	}

	h.printf(
		"\nИгра: %s\nТип: %s\nСтоимость: %0.2f\nИздатель: %s\n\n",
		game.Name,
		game.Type,
		game.Cost,
		game.Publisher,
	)
}

func (h *Handler) PrintAllGames(ctx context.Context) {
	games, err := h.gameService.GetAllGames(ctx)
	if err != nil {
		h.printf("Не получилось получить все игры\n\n")
		return
	}

	for _, game := range games {
		h.printf(
			"ID: %s\nИгра: %s\nТип: %s\nСтоимость: %0.2f\nИздатель: %s\n\n",
			game.ID,
			game.Name,
			game.Type,
			game.Cost,
			game.Publisher,
		)
	}
}

func (h *Handler) PrintAllAdditionalContentByGameID(ctx context.Context) {
	var id string
	for {
		id = h.getStringValue("id базовой")
		if h.stop {
			return
		}

		_, err := h.gameService.GetGameByID(ctx, id)
		if err != nil {
			h.printf("Игра с таким id отсуствует, попробуйте ещё раз\n\n")
			continue
		}

		break
	}

	games, err := h.gameService.GetAdditionalContentByGameBaseID(ctx, id)
	if err != nil {
		h.printf("Не получилось получить дополнения игры\n\n")
		return
	}

	for _, game := range games {
		h.printf(
			"Название: %s\nСтоимость: %0.2f\nИздатель: %s\n\n",
			game.Name,
			game.Cost,
			game.Publisher,
		)
	}
}

func (h *Handler) AddGame(ctx context.Context) (string, error) {
	game := &models.Game{}

	game.Type = h.getGameType()
	if h.stop {
		return "", errInputClosed
	}

	if game.Type == models.ContentGameTypeAdditional || game.Type == models.GameTypePromo {
		var baseGame *models.Game
		for {
			baseID := h.getStringValue("id базовой игры")
			if h.stop {
				return "", errInputClosed
			}

			found, err := h.gameService.GetGameByID(ctx, baseID)
			if err != nil {
				h.printf("Игра с таким id отсуствует, попробуйте ещё раз\n\n")
				continue
			}

			baseGame = found
			break
		}

		game.BaseGameID = &baseGame.ID

		tag := "дополнения"
		if game.Type == models.GameTypePromo {
			tag = "промо набора"
		}

		game.Name = baseGame.Name + ". " + h.getStringValue(fmt.Sprintf("название %s", tag))
		game.Cost = h.getFloatValue(fmt.Sprintf("стоимость %s", tag))
		game.Publisher = baseGame.Publisher

		if h.stop {
			return "", errInputClosed
		}

		created, err := h.gameService.AddGame(ctx, game)
		if err != nil {
			return "", err
		}

		return created.ID, nil
	}

	game.Name = h.getStringValue("название")
	game.Cost = h.getFloatValue("стоимость")
	game.Publisher = h.getStringValue("издателя")

	if h.stop {
		return "", errInputClosed
	}

	created, err := h.gameService.AddGame(ctx, game)
	if err != nil {
		return "", err
	}

	return created.ID, nil
}

func (h *Handler) getGameType() models.GameType {
	for {
		h.printf(
			"Доступные типы игры:\n1. %s\n2. %s\n3. %s\n",
			models.GameTypeMain,
			models.ContentGameTypeAdditional,
			models.GameTypePromo,
		)
		choice := h.getInt64Value("тип")
		if h.stop {
			return ""
		}

		switch choice {
		case 1:
			return models.GameTypeMain
		case 2:
			return models.ContentGameTypeAdditional
		case 3:
			return models.GameTypePromo
		default:
			h.printf("Выбран не существующий тип игры, попробуйте ещё раз\n\n")
		}
	}
}

func (h *Handler) getStringValue(in string) string {
	for {
		h.printf("Введите %s игры: ", in)

		val, ok := h.scan()
		if !ok {
			return ""
		}

		switch val {
		case "":
			h.printf("Пустой ввод, попробуйте ещё раз\n\n")
		default:
			return val
		}
	}
}

func (h *Handler) getFloatValue(in string) float64 {
	for {
		h.printf("Введите %s игры: ", in)

		input, ok := h.scan()
		if !ok {
			return 0
		}

		if input == "" {
			h.printf("Пустой ввод, попробуйте ещё раз\n\n")
			continue
		}

		val, err := strconv.ParseFloat(strings.TrimSpace(input), 64)
		if err != nil {
			h.printf("Произошла ошибка конвертации, попробуйте ещё раз\n\n")
			continue
		}

		switch {
		case math.IsNaN(val) || math.IsInf(val, 0):
			h.printf("Некорректный ввод (NaN/Infinity), попробуйте ещё раз\n\n")
		case val < 0:
			h.printf("Значение не может быть отрицательным, попробуйте ещё раз\n\n")
		default:
			return val
		}
	}
}

func (h *Handler) getInt64Value(in string) int64 {
	for {
		h.printf("Введите %s игры: ", in)

		input, ok := h.scan()
		if !ok {
			return 0
		}

		if input == "" {
			h.printf("Пустой ввод, попробуйте ещё раз\n\n")
			continue
		}

		val, err := strconv.ParseInt(input, 10, 64)
		if err != nil {
			h.printf("Произошла ошибка конвертации, попробуйте ещё раз\n\n")
			continue
		}

		switch {
		case val < 0:
			h.printf("Значение не может быть отрицательным, попробуйте ещё раз\n\n")
		default:
			return val
		}
	}
}

func (h *Handler) printf(format string, args ...any) {
	_, _ = fmt.Fprintf(h.out, format, args...)
}

func (h *Handler) scan() (string, bool) {
	if !h.scanner.Scan() {
		h.stop = true
		h.printf("Произошла ошибка, попробуйте ещё раз\n\n")

		return "", false
	}

	return h.scanner.Text(), true
}
