package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"LinkTracker/internal/domain/schemas"
)

type BotAPIClient interface {
	SendUpdate(update *schemas.LinkUpdateResponse) error
}

// BotClient - структура для работы с API сервера.
type BotClient struct {
	BaseURL string
	client  *http.Client
}

// NewBotClient создает новый экземпляр BotClient.
func NewBotClient(baseURL string) *BotClient {
	return &BotClient{
		BaseURL: baseURL,
		client:  &http.Client{},
	}
}

// sendRequest отправляет HTTP-запрос и обрабатывает ответ.
func (c *BotClient) sendRequest(method, path string, headers map[string]string, body io.Reader, result interface{}) error {
	url := c.BaseURL + path

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode >= 400 {
		var apiError schemas.APIErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiError); err != nil {
			return fmt.Errorf("failed to decode error response: %w", err)
		}

		return fmt.Errorf("API error: %s (code: %s)", apiError.Description, apiError.Code)
	}

	if result != nil {
		if err := json.NewDecoder(resp.Body).Decode(result); err != nil {
			return fmt.Errorf("failed to decode response: %w", err)
		}
	}

	return nil
}

// SendUpdate отправляет обновление на сервер.
func (c *BotClient) SendUpdate(update *schemas.LinkUpdateResponse) error {
	path := "/updates"

	body, err := json.Marshal(update)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	return c.sendRequest("POST", path, nil, bytes.NewReader(body), nil)
}
