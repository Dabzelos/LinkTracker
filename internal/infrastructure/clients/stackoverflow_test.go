package clients_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"

	"LinkTracker/internal/infrastructure/clients"
)

func TestStackOverflowClient_GetQuestionUpdatedAt_Success(t *testing.T) {
	mockID := "123456"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/123456", r.URL.Path) // Проверяем корректность запроса

		response := map[string]interface{}{
			"items": []map[string]interface{}{
				{"last_activity_date": time.Now().Unix()},
			},
		}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer ts.Close()

	client := clients.StackOverflowClient{BaseURL: ts.URL, Client: &http.Client{}}
	updatedAt, err := client.GetQuestionUpdatedAt(fmt.Sprintf("https://stackoverflow.com/questions/%s", mockID))

	assert.NoError(t, err)
	assert.False(t, updatedAt.IsZero())
}

func TestStackOverflowClient_GetQuestionUpdatedAt_BadRequest(t *testing.T) {
	mockID := "123456"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
	}))
	defer ts.Close()

	client := clients.StackOverflowClient{BaseURL: ts.URL, Client: &http.Client{}}
	_, err := client.GetQuestionUpdatedAt(fmt.Sprintf("https://stackoverflow.com/questions/%s", mockID))

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected status code: 400")
}

func TestStackOverflowClient_GetQuestionUpdatedAt_DecodeError(t *testing.T) {
	mockID := "123456"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{invalid json}"))
	}))
	defer ts.Close()

	client := clients.StackOverflowClient{BaseURL: ts.URL, Client: &http.Client{}}
	_, err := client.GetQuestionUpdatedAt(fmt.Sprintf("https://stackoverflow.com/questions/%s", mockID))

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to decode response")
}

func TestStackOverflowClient_GetQuestionUpdatedAt_EmptyResponse(t *testing.T) {
	mockID := "123456"

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(map[string]interface{}{
			"items": []interface{}{},
		})
	}))
	defer ts.Close()

	client := clients.StackOverflowClient{BaseURL: ts.URL, Client: &http.Client{}}
	_, err := client.GetQuestionUpdatedAt(fmt.Sprintf("https://stackoverflow.com/questions/%s", mockID))

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "no question found with ID")
}
