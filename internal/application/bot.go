package application

import (
	"log/slog"

	"LinkTracker/internal/domain/core"
	myErr "LinkTracker/internal/domain/error"
)

type BotApp struct {
	Bot *core.Bot
}

func NewBotApplication(logger *slog.Logger, token, scrapperServerURL, botServerURL string) (*BotApp, error) {
	Bot, err := core.NewBot(token, scrapperServerURL, botServerURL, logger)
	if err != nil {
		logger.Error("Failed to create tgBot", slog.String("err", err.Error()))
		return nil, myErr.ErrInvalidBotToken{}
	}

	return &BotApp{Bot: Bot}, nil
}

func (a *BotApp) Start() {
	a.Bot.Start()
}
