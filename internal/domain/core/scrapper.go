package core

import (
	"log/slog"

	"LinkTracker/internal/domain/repository"
	"LinkTracker/internal/infrastructure/clients"
	"LinkTracker/internal/infrastructure/server"
)

// Scrapper - модель скрапера.
type Scrapper struct {
	Server              *server.ScrapperServer
	BotClient           *clients.BotClient
	Logger              *slog.Logger
	GitHubClient        *clients.GitHubClient
	StackOverflowClient *clients.StackOverflowClient
}

func NewScraper(botServerURL, scrapperServerURL string, repo repository.Repo, logger *slog.Logger) *Scrapper {
	return &Scrapper{
		Server:              server.NewScrapperServer(scrapperServerURL, repo, logger),
		BotClient:           clients.NewBotClient("http://" + botServerURL),
		GitHubClient:        clients.NewGitHubClient(),
		StackOverflowClient: clients.NewStackOverflowClient(),
		Logger:              logger,
	}
}

func (s *Scrapper) Start() {
	if err := s.Server.Start(); err != nil {
		s.Logger.Error("failed to start scraper server", "error", err)
		return
	}
}
