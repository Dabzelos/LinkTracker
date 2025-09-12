package main

import (
	"log/slog"

	"LinkTracker/cmd/config"
	"LinkTracker/internal/application"
	"LinkTracker/pkg/logger"
)

func main() {
	fileLogger := logger.NewLogger()

	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		fileLogger.Logger().Error("Failed to load config:", slog.String("error", err.Error()))

		return
	}

	app, err := application.NewBotApplication(fileLogger.Logger(), cfg.Bot.Token, cfg.Scrapper.ServerURL, cfg.Bot.ServerURL)
	if err != nil {
		fileLogger.Logger().Error("Failed to create BotApp", err.Error(), "error")

		return
	}

	app.Start()
}
