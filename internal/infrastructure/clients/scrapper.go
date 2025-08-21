package clients

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	myErr "LinkTracker/internal/domain/error"
	"LinkTracker/internal/domain/schemas"
)

const links = "/links"

// ScrapperAPIClient - интерфейс для клиента.
type ScrapperAPIClient interface {
	RegisterChat(id int64) error
	DeleteChat(id int64) error
	GetAllLinks(id int64) (schemas.ListLinksResponse, error)
	AddLink(id int64, link schemas.AddLinkRequest) (schemas.LinkResponse, error)
	DeleteLink(id int64, link schemas.RemoveLinkRequest) error
}

// ScrapperClient - структура для работы с API.
type ScrapperClient struct {
	BaseURL string
	client  *http.Client
}

func NewScrapperClient(baseURL string) *ScrapperClient {
	return &ScrapperClient{BaseURL: baseURL, client: &http.Client{}}
}

func (c *ScrapperClient) sendRequest(method, path string, headers map[string]string, body io.Reader, result interface{}) error {
	url := c.BaseURL + path

	req, err := http.NewRequest(method, url, body)
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusBadRequest || resp.StatusCode == http.StatusNotFound {
		var apiError schemas.APIErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiError); err != nil {
			return fmt.Errorf("failed to decode error response: %w", err)
		}

		if apiError.Description == "Duplicate Link" {
			return myErr.DuplicateLink{}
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

func (c *ScrapperClient) RegisterChat(id int64) error {
	path := fmt.Sprintf("/tg-chat/%d", id)
	return c.sendRequest("POST", path, nil, nil, nil)
}

func (c *ScrapperClient) DeleteChat(id int64) error {
	path := fmt.Sprintf("/tg-chat/%d", id)
	return c.sendRequest("DELETE", path, nil, nil, nil)
}

func (c *ScrapperClient) GetAllLinks(id int64) (schemas.ListLinksResponse, error) {
	path := "/links"
	headers := map[string]string{"id": fmt.Sprintf("%d", id)}

	var result schemas.ListLinksResponse
	err := c.sendRequest("GET", path, headers, nil, &result)

	return result, err
}

func (c *ScrapperClient) AddLink(id int64, link schemas.AddLinkRequest) (schemas.LinkResponse, error) {
	headers := map[string]string{"id": fmt.Sprintf("%d", id)}

	body, err := json.Marshal(link)
	if err != nil {
		return schemas.LinkResponse{}, fmt.Errorf("failed to marshal request body: %w", err)
	}

	var result schemas.LinkResponse
	err = c.sendRequest("POST", links, headers, bytes.NewReader(body), &result)

	return result, err
}

func (c *ScrapperClient) DeleteLink(id int64, link schemas.RemoveLinkRequest) error {
	headers := map[string]string{"id": fmt.Sprintf("%d", id)}

	body, err := json.Marshal(link)
	if err != nil {
		return fmt.Errorf("failed to marshal request body: %w", err)
	}

	url := c.BaseURL + links

	req, err := http.NewRequest("DELETE", url, bytes.NewReader(body))
	if err != nil {
		return fmt.Errorf("failed to create request: %w", err)
	}

	req.Header.Set("Content-Type", "application/json")

	for key, value := range headers {
		req.Header.Set(key, value)
	}

	resp, err := c.client.Do(req)
	if err != nil {
		return fmt.Errorf("failed to send request: %w", err)
	}

	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		var apiError schemas.APIErrorResponse
		if err := json.NewDecoder(resp.Body).Decode(&apiError); err != nil {
			return fmt.Errorf("failed to decode error response: %w", err)
		}

		if apiError.Description == "Link NotFound" {
			return myErr.ErrLinkNotFound{}
		}

		return fmt.Errorf("API error: %s (code: %s)", apiError.Description, apiError.Code)
	}

	return nil
}
