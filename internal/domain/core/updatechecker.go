package core

import (
	"fmt"
	"log/slog"
	"time"

	"LinkTracker/internal/domain/repository"
	"LinkTracker/internal/domain/schemas"
	"LinkTracker/internal/infrastructure/clients"
	"LinkTracker/pkg/urltools"
)

type LinkUpdater struct {
	BotClient           clients.BotAPIClient
	GitHubClient        clients.GitHubAPIClient
	StackOverflowClient clients.StackOverFlowAPIClient
	Repository          repository.Repo
	Logger              *slog.Logger
}

func NewLinkUpdater(botServerURL string, repo repository.Repo, logger *slog.Logger) *LinkUpdater {
	return &LinkUpdater{
		BotClient:           clients.NewBotClient("http://" + botServerURL),
		GitHubClient:        clients.NewGitHubClient(),
		StackOverflowClient: clients.NewStackOverflowClient(),
		Repository:          repo,
		Logger:              logger,
	}
}

func (l *LinkUpdater) ProcessLinkUpdate(link string) error {
	var updatedTime time.Time

	var updateDetails interface{}

	switch {
	case urltools.IsGitHubLink(link):
		details, err := l.GitHubClient.FetchLatestRepoUpdateDetails(link)
		if err != nil {
			l.Logger.Error("Ошибка при получении обновления из GitHub", "url", link, "error", err)
			return err
		}

		updatedTime = details.CreatedAt
		updateDetails = details
	case urltools.IsStackOverflowLink(link):
		details, err := l.StackOverflowClient.FetchLatestThreadUpdate(link)
		if err != nil {
			l.Logger.Error("Ошибка при получении обновления из StackOverflow", "url", link, "error", err)
			return err
		}

		updatedTime = details.CreatedAt
		updateDetails = details
	default:
		return fmt.Errorf("unsupported link type: %s", link)
	}

	if !updatedTime.After(time.Now().Add(-1 * time.Hour)) {
		return nil
	}

	chatIDs, err := l.Repository.GetChatIDsByLink(link)
	if err != nil {
		l.Logger.Error("Ошибка при получении ID чатов", "url", link, "error", err)
		return err
	}

	update := schemas.LinkUpdateResponse{
		URL:       link,
		TgChatIDs: chatIDs,
	}

	switch details := updateDetails.(type) {
	case clients.GitHubUpdateDetails:
		update.UpdateType = details.Type
		update.Title = details.Title
		update.Username = details.Username
		update.CreatedAt = details.CreatedAt
		update.Preview = details.Preview
	case clients.SOUpdateDetails:
		update.UpdateType = "StackOverflow"
		update.Title = details.QuestionText
		update.Username = details.Username
		update.CreatedAt = details.CreatedAt
		update.Preview = details.Preview
	default:
		return fmt.Errorf("неподдерживаемый тип обновления")
	}

	if err = l.BotClient.SendUpdate(&update); err != nil {
		l.Logger.Error("Ошибка при отправке обновления", "url", link, "error", err)
		return err
	}

	return nil
}
