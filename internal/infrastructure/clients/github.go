package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"LinkTracker/pkg/urltools"
)

const previewLenLimit = 200

type GitHubAPIClient interface {
	GetRepoUpdatedAt(repoURL string) (time.Time, error)
	FetchLatestRepoUpdateDetails(repoURL string) (GitHubUpdateDetails, error)
}

// GitHubClient - клиент для работы с GitHub API.
type GitHubClient struct {
	BaseURL string
	Client  *http.Client
}

type GitHubUpdateDetails struct {
	Type      string    // "Pull Request" или "Issue"
	Title     string    // название PR или Issue
	Username  string    // имя пользователя (создателя)
	CreatedAt time.Time // время создания
	Preview   string    // превью описания (первые 200 символов)
}

type PullRequest struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	User  struct {
		Login string `json:"login"`
	} `json:"user"`
	CreatedAt time.Time `json:"created_at"`
}

type Issue struct {
	Title string `json:"title"`
	Body  string `json:"body"`
	User  struct {
		Login string `json:"login"`
	} `json:"user"`
	CreatedAt   time.Time `json:"created_at"`
	PullRequest *struct{} `json:"pull_request,omitempty"`
}

// NewGitHubClient создает новый экземпляр GitHubClient.
func NewGitHubClient() *GitHubClient {
	return &GitHubClient{
		BaseURL: "https://api.github.com",
		Client:  &http.Client{},
	}
}

// GetRepoUpdatedAt возвращает время последнего обновления репозитория.
func (c *GitHubClient) GetRepoUpdatedAt(repoURL string) (time.Time, error) {
	owner, repo, err := urltools.ExtractGitHubOwnerAndRepo(repoURL)
	if err != nil {
		return time.Time{}, err
	}

	url := fmt.Sprintf("%s/repos/%s/%s", c.BaseURL, owner, repo)

	resp, err := c.Client.Get(url)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return time.Time{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var repoInfo struct {
		UpdatedAt time.Time `json:"updated_at"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&repoInfo); err != nil {
		return time.Time{}, fmt.Errorf("failed to decode response: %w", err)
	}

	return repoInfo.UpdatedAt, nil
}

func truncatePreview(text string) string {
	if len(text) > previewLenLimit {
		return text[:previewLenLimit]
	}

	return text
}

func (c *GitHubClient) FetchLatestRepoUpdateDetails(repoURL string) (GitHubUpdateDetails, error) {
	var latestUpdate GitHubUpdateDetails

	owner, repo, err := urltools.ExtractGitHubOwnerAndRepo(repoURL)
	if err != nil {
		return latestUpdate, fmt.Errorf("ошибка извлечения owner/repo: %w", err)
	}

	prs, err := c.fetchPullRequests(owner, repo)
	if err != nil {
		return latestUpdate, err
	}

	issues, err := c.fetchIssues(owner, repo)
	if err != nil {
		return latestUpdate, err
	}

	pureIssues := filterPureIssues(issues)
	latestUpdate = getLatestUpdate(prs, pureIssues)

	if latestUpdate.CreatedAt.IsZero() {
		return latestUpdate, fmt.Errorf("не найдено обновлений для репозитория")
	}

	return latestUpdate, nil
}

func (c *GitHubClient) fetchPullRequests(owner, repo string) ([]PullRequest, error) {
	prURL := fmt.Sprintf("%s/repos/%s/%s/pulls?state=all&sort=created&direction=desc", c.BaseURL, owner, repo)
	resp, err := c.Client.Get(prURL)

	if err != nil {
		return nil, fmt.Errorf("не удалось получить пулл-реквесты: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ошибка получения PR: %d", resp.StatusCode)
	}

	var prs []PullRequest
	if err := json.NewDecoder(resp.Body).Decode(&prs); err != nil {
		return nil, fmt.Errorf("ошибка декодирования PR: %w", err)
	}

	return prs, nil
}

func (c *GitHubClient) fetchIssues(owner, repo string) ([]Issue, error) {
	issueURL := fmt.Sprintf("%s/repos/%s/%s/issues?state=all&sort=created&direction=desc", c.BaseURL, owner, repo)
	resp, err := c.Client.Get(issueURL)

	if err != nil {
		return nil, fmt.Errorf("не удалось получить issue: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ошибка получения issue: %d", resp.StatusCode)
	}

	var issues []Issue
	if err := json.NewDecoder(resp.Body).Decode(&issues); err != nil {
		return nil, fmt.Errorf("ошибка декодирования issue: %w", err)
	}

	return issues, nil
}

func filterPureIssues(issues []Issue) []Issue {
	var pureIssues []Issue

	for _, issue := range issues {
		if issue.PullRequest == nil {
			pureIssues = append(pureIssues, issue)
		}
	}

	return pureIssues
}

func getLatestUpdate(prs []PullRequest, issues []Issue) GitHubUpdateDetails {
	var latestUpdate GitHubUpdateDetails

	var latestTime time.Time

	for _, pr := range prs {
		if pr.CreatedAt.After(latestTime) {
			latestTime = pr.CreatedAt
			latestUpdate = GitHubUpdateDetails{
				Type:      "Pull Request",
				Title:     pr.Title,
				Username:  pr.User.Login,
				CreatedAt: pr.CreatedAt,
				Preview:   truncatePreview(strings.TrimSpace(pr.Body)),
			}
		}
	}

	for _, issue := range issues {
		if issue.CreatedAt.After(latestTime) {
			latestTime = issue.CreatedAt
			latestUpdate = GitHubUpdateDetails{
				Type:      "Issue",
				Title:     issue.Title,
				Username:  issue.User.Login,
				CreatedAt: issue.CreatedAt,
				Preview:   truncatePreview(strings.TrimSpace(issue.Body)),
			}
		}
	}

	return latestUpdate
}
