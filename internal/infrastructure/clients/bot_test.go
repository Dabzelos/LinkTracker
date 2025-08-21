package clients_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	"LinkTracker/internal/domain/schemas"
	"LinkTracker/internal/infrastructure/clients"
)

func TestBotClient_SendUpdate_Success(t *testing.T) {
	update := schemas.LinkUpdateResponse{
		ID:          1,
		URL:         "https://example.com",
		Description: "Example link",
		TgChatIDs:   []int64{123, 456},
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/updates", r.URL.Path)
		assert.Equal(t, "POST", r.Method)

		var requestBody schemas.LinkUpdateResponse
		err := json.NewDecoder(r.Body).Decode(&requestBody)
		assert.NoError(t, err)
		assert.Equal(t, update, requestBody)

		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	client := clients.NewBotClient(ts.URL)
	err := client.SendUpdate(&update)

	assert.NoError(t, err)
}

func TestBotClient_SendUpdate_BadRequestError(t *testing.T) {
	update := schemas.LinkUpdateResponse{
		ID:          1,
		URL:         "https://example.com",
		Description: "Example link",
		TgChatIDs:   []int64{123, 456},
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(schemas.APIErrorResponse{
			Description: "Invalid request",
			Code:        "400",
		})
	}))
	defer ts.Close()

	client := clients.NewBotClient(ts.URL)
	err := client.SendUpdate(&update)

	expectedErr := fmt.Errorf("API error: Invalid request (code: 400)")
	assert.EqualError(t, err, expectedErr.Error())
}

func TestBotClient_SendUpdate_NetworkError(t *testing.T) {
	update := schemas.LinkUpdateResponse{
		ID:          1,
		URL:         "https://example.com",
		Description: "Example link",
		TgChatIDs:   []int64{123, 456},
	}

	ts := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	ts.Close()

	client := clients.NewBotClient(ts.URL)
	err := client.SendUpdate(&update)

	assert.ErrorContains(t, err, "failed to send request")
}
