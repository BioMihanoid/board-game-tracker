package models

type GameType string

const (
	GameTypeMain              GameType = "Основная игра"
	ContentGameTypeAdditional GameType = "Дополнение"
	GameTypePromo             GameType = "Промо"
)

func (t GameType) IsValid() bool {
	switch t {
	case GameTypeMain, ContentGameTypeAdditional, GameTypePromo:
		return true
	default:
		return false
	}
}
