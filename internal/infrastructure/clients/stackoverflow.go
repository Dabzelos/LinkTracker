package clients

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"

	"LinkTracker/pkg/urltools"
)

type StackOverFlowAPIClient interface {
	GetQuestionUpdatedAt(repoURL string) (time.Time, error)
	FetchLatestThreadUpdate(questionURL string) (SOUpdateDetails, error)
}

// StackOverflowClient - клиент для работы с Stack Overflow API.
type StackOverflowClient struct {
	BaseURL string
	Client  *http.Client
}

// NewStackOverflowClient создает новый экземпляр StackOverflowClient.
func NewStackOverflowClient() *StackOverflowClient {
	return &StackOverflowClient{
		BaseURL: "https://api.stackexchange.com/2.3/questions",
		Client:  &http.Client{},
	}
}

// GetQuestionUpdatedAt возвращает время последнего обновления вопроса.
func (c *StackOverflowClient) GetQuestionUpdatedAt(questionURL string) (time.Time, error) {
	questionID, err := urltools.ExtractStackOverFlowQuestionID(questionURL)
	if err != nil {
		return time.Time{}, err
	}

	url := fmt.Sprintf("%s/%s?order=desc&sort=activity&site=stackoverflow", c.BaseURL, questionID)

	resp, err := c.Client.Get(url)
	if err != nil {
		return time.Time{}, fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return time.Time{}, fmt.Errorf("unexpected status code: %d", resp.StatusCode)
	}

	var response struct {
		Items []struct {
			LastActivityDate int64 `json:"last_activity_date"`
		} `json:"items"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&response); err != nil {
		return time.Time{}, fmt.Errorf("failed to decode response: %w", err)
	}

	if len(response.Items) == 0 {
		return time.Time{}, fmt.Errorf("no question found with ID: %s", questionID)
	}

	return time.Unix(response.Items[0].LastActivityDate, 0), nil
}

// SOUpdateDetails содержит данные обновления темы StackOverflow.
type SOUpdateDetails struct {
	QuestionText string
	Username     string
	CreatedAt    time.Time
	Preview      string
}

// helper для извлечения ID вопроса из URL.
func extractQuestionID(questionURL string) (string, error) {
	parts := strings.Split(questionURL, "/questions/")
	if len(parts) < 2 {
		return "", fmt.Errorf("не удалось извлечь ID вопроса из URL")
	}

	rest := parts[1]
	idParts := strings.Split(rest, "/")

	return idParts[0], nil
}

func (c *StackOverflowClient) FetchLatestThreadUpdate(questionURL string) (SOUpdateDetails, error) {
	var update SOUpdateDetails

	questionID, err := extractQuestionID(questionURL)
	if err != nil {
		return update, err
	}

	update.QuestionText, err = c.fetchQuestionTitle(questionID)
	if err != nil {
		return update, err
	}

	answers, err := c.fetchAnswers(questionID)
	if err != nil {
		return update, err
	}

	comments, err := c.fetchComments(questionID)
	if err != nil {
		return update, err
	}

	return c.getLatestUpdate(answers, comments)
}

func (c *StackOverflowClient) fetchQuestionTitle(questionID string) (string, error) {
	questionAPI := fmt.Sprintf("%s/%s?site=stackoverflow&filter=default", c.BaseURL, questionID)
	resp, err := c.Client.Get(questionAPI)

	if err != nil {
		return "", fmt.Errorf("не удалось выполнить HTTP-запрос: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return "", fmt.Errorf("неожиданный статус-код для вопроса: %d", resp.StatusCode)
	}

	var questionResp struct {
		Items []struct {
			Title string `json:"title"`
		} `json:"items"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&questionResp); err != nil {
		return "", fmt.Errorf("ошибка декодирования данных вопроса: %w", err)
	}

	if len(questionResp.Items) == 0 {
		return "", fmt.Errorf("вопрос не найден")
	}

	return questionResp.Items[0].Title, nil
}

func (c *StackOverflowClient) fetchAnswers(questionID string) ([]SOUpdateDetails, error) {
	answersAPI := fmt.Sprintf("https://api.stackexchange.com/2.3/"+
		"questions/%s/answers?order=desc&sort=creation&site=stackoverflow&filter=withbody", questionID)
	return c.fetchUpdates(answersAPI)
}

func (c *StackOverflowClient) fetchComments(questionID string) ([]SOUpdateDetails, error) {
	commentsAPI := fmt.Sprintf("https://api.stackexchange.com/2.3/questions/"+
		"%s/comments?order=desc&sort=creation&site=stackoverflow&filter=withbody", questionID)
	return c.fetchUpdates(commentsAPI)
}

func (c *StackOverflowClient) fetchUpdates(apiURL string) (updates []SOUpdateDetails, err error) {
	resp, err := c.Client.Get(apiURL)
	if err != nil {
		return nil, err
	}

	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("ошибка получения issue: %d", resp.StatusCode)
	}
	defer resp.Body.Close()

	var respData struct {
		Items []struct {
			Body         string `json:"body"`
			CreationDate int64  `json:"creation_date"`
			Owner        struct {
				DisplayName string `json:"display_name"`
			} `json:"owner"`
		} `json:"items"`
	}

	if err := json.NewDecoder(resp.Body).Decode(&respData); err != nil {
		return nil, fmt.Errorf("ошибка декодирования данных: %w", err)
	}

	for _, item := range respData.Items {
		updates = append(updates, SOUpdateDetails{
			Username:  item.Owner.DisplayName,
			CreatedAt: time.Unix(item.CreationDate, 0),
			Preview:   truncatePreview(stripHTML(item.Body)),
		})
	}

	return updates, nil
}

func (c *StackOverflowClient) getLatestUpdate(answers, comments []SOUpdateDetails) (SOUpdateDetails, error) {
	var latestUpdate SOUpdateDetails

	var latestTime time.Time

	for _, update := range append(answers, comments...) {
		if update.CreatedAt.After(latestTime) {
			latestTime = update.CreatedAt
			latestUpdate = update
		}
	}

	if latestTime.IsZero() {
		return latestUpdate, fmt.Errorf("не найдено ответов или комментариев для вопроса")
	}

	return latestUpdate, nil
}

func stripHTML(s string) string {
	replacer := strings.NewReplacer("<p>", "", "</p>", "\n", "<br>", "\n", "<br/>", "\n")
	return replacer.Replace(s)
}
