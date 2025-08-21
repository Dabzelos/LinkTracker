package main

import (
	"context"
	"log/slog"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"LinkTracker/cmd/config"
	"LinkTracker/internal/application"
	"LinkTracker/pkg/logger"
)

func main() {
	fileLogger := logger.NewFileLogger("scrapper_logs.txt")
	cfg, err := config.LoadConfig("cmd/config/config.yaml")

	if err != nil {
		fileLogger.Logger().Error("Failed to load config:", slog.String("error", err.Error()))
		return
	}

	connConfig, err := pgxpool.ParseConfig(cfg.DB.DSN)
	if err != nil {
		fileLogger.Logger().Error("Failed to parse DSN:", slog.String("error", err.Error()))

		return
	}

	ctx := context.Background()

	pool, err := pgxpool.NewWithConfig(ctx, connConfig)
	if err != nil {
		fileLogger.Logger().Error("Failed to load config:", slog.String("error", err.Error()))

		return
	}
	defer pool.Close()

	pool.Config().HealthCheckPeriod = 5 * time.Minute
	pool.Config().MaxConns = 100
	pool.Config().MinConns = 2

	if err := pool.Ping(ctx); err != nil {
		fileLogger.Logger().Error("Failed to ping database:", slog.String("error", err.Error()))

		return
	}

	app := application.NewScrapperApplication(fileLogger.Logger(), cfg.Bot.ServerURL,
		cfg.Scrapper.ServerURL, cfg.DB.BatchSize, cfg.Scrapper.NumWorkers, pool)
	app.Start()
}
