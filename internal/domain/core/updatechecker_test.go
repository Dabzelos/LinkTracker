package core_test

import (
	"log/slog"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"LinkTracker/internal/domain/core"
	repomocks "LinkTracker/internal/domain/repository/mocks"
	"LinkTracker/internal/domain/schemas"
	"LinkTracker/internal/infrastructure/clients"
	clientmocks "LinkTracker/internal/infrastructure/clients/mocks"
)

func TestLinkUpdater_ProcessLinkUpdateSuccess(t *testing.T) {
	mockRepo := repomocks.NewRepo(t)
	mockBot := clientmocks.NewBotAPIClient(t)
	mockGH := clientmocks.NewGitHubAPIClient(t)
	mockSO := clientmocks.NewStackOverFlowAPIClient(t)

	logger := slog.Default()

	updater := &core.LinkUpdater{
		BotClient:           mockBot,
		GitHubClient:        mockGH,
		StackOverflowClient: mockSO,
		Repository:          mockRepo,
		Logger:              logger,
	}

	t.Run("should send update when link has recent changes", func(t *testing.T) {
		link := "https://github.com/user/repo"
		chatIDs := []int64{123, 456}
		updatedAt := time.Now().Add(-30 * time.Minute)

		mockGH.On("FetchLatestRepoUpdateDetails", link).
			Return(clients.GitHubUpdateDetails{
				CreatedAt: updatedAt,
				Title:     "Test Repo",
				Username:  "user",
				Type:      "push",
				Preview:   "Test commit",
			}, nil)

		mockRepo.On("GetChatIDsByLink", link).Return(chatIDs, nil)

		expectedUpdate := &schemas.LinkUpdateResponse{
			URL:        link,
			TgChatIDs:  chatIDs,
			UpdateType: "push",
			Title:      "Test Repo",
			Username:   "user",
			CreatedAt:  updatedAt,
			Preview:    "Test commit",
		}

		mockBot.On("SendUpdate", expectedUpdate).Return(nil)

		err := updater.ProcessLinkUpdate(link)

		assert.NoError(t, err)
		mockGH.AssertCalled(t, "FetchLatestRepoUpdateDetails", link)
		mockRepo.AssertCalled(t, "GetChatIDsByLink", link)
		mockBot.AssertCalled(t, "SendUpdate", expectedUpdate)
	})
}

func TestLinkUpdater_ProcessLinkUpdate_NoUpdates(t *testing.T) {
	mockRepo := repomocks.NewRepo(t)
	mockBot := clientmocks.NewBotAPIClient(t)
	mockGH := clientmocks.NewGitHubAPIClient(t)
	mockSO := clientmocks.NewStackOverFlowAPIClient(t)

	logger := slog.Default()

	updater := &core.LinkUpdater{
		BotClient:           mockBot,
		GitHubClient:        mockGH,
		StackOverflowClient: mockSO,
		Repository:          mockRepo,
		Logger:              logger,
	}

	t.Run("should not send update if no recent changes", func(t *testing.T) {
		link := "https://stackoverflow.com/questions/123"
		updatedAt := time.Now().Add(-2 * time.Hour)

		mockSO.On("FetchLatestThreadUpdate", link).
			Return(clients.SOUpdateDetails{
				CreatedAt:    updatedAt,
				QuestionText: "Test Question",
				Username:     "user",
				Preview:      "Test answer",
			}, nil)

		err := updater.ProcessLinkUpdate(link)

		assert.NoError(t, err)

		mockSO.AssertCalled(t, "FetchLatestThreadUpdate", link)
		mockGH.AssertNotCalled(t, "FetchLatestRepoUpdateDetails")
		mockRepo.AssertNotCalled(t, "GetChatIDsByLink")
		mockBot.AssertNotCalled(t, "SendUpdate")
	})
}

func TestLinkUpdater_ProcessLinkUpdate_Updates_ErrNoChats(t *testing.T) {
	mockRepo := repomocks.NewRepo(t)
	mockBot := clientmocks.NewBotAPIClient(t)
	mockGH := clientmocks.NewGitHubAPIClient(t)
	mockSO := clientmocks.NewStackOverFlowAPIClient(t)

	logger := slog.Default()

	updater := &core.LinkUpdater{
		BotClient:           mockBot,
		GitHubClient:        mockGH,
		StackOverflowClient: mockSO,
		Repository:          mockRepo,
		Logger:              logger,
	}

	t.Run("should handle error getting chat IDs", func(t *testing.T) {
		link := "https://github.com/user/repo"
		updatedAt := time.Now().Add(-30 * time.Minute)

		mockGH.On("FetchLatestRepoUpdateDetails", link).
			Return(clients.GitHubUpdateDetails{
				CreatedAt: updatedAt,
				Title:     "Test Repo",
				Username:  "user",
				Type:      "push",
				Preview:   "Test commit",
			}, nil)

		mockRepo.On("GetChatIDsByLink", link).Return([]int64{}, assert.AnError)

		err := updater.ProcessLinkUpdate(link)

		assert.Error(t, err)
		mockBot.AssertNotCalled(t, "SendUpdate")
	})
}
