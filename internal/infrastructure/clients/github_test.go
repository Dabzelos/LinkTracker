package clients_test

import (
	"LinkTracker/internal/infrastructure/clients"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/stretchr/testify/assert"
)

const gitLink = "https://github.com/owner/repo"

func TestGitHubClient_GetRepoUpdatedAt_Success(t *testing.T) {
	mockTime := time.Now()
	repoJSON, _ := json.Marshal(map[string]string{"updated_at": mockTime.Format(time.RFC3339)})

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/repos/owner/repo", r.URL.Path)
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write(repoJSON)
	}))
	defer ts.Close()

	client := clients.GitHubClient{BaseURL: ts.URL, Client: &http.Client{}}
	url := gitLink

	updatedAt, err := client.GetRepoUpdatedAt(url)

	assert.NoError(t, err)
	assert.WithinDuration(t, mockTime, updatedAt, time.Second)
}

func TestGitHubClient_GetRepoUpdatedAt_DecodeError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{invalid json}"))
	}))
	defer ts.Close()

	client := clients.GitHubClient{BaseURL: ts.URL, Client: &http.Client{}}
	url := gitLink

	_, err := client.GetRepoUpdatedAt(url)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to decode response")
}

func TestGitHubClient_GetRepoUpdatedAt_NetworkError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	ts.Close()

	client := clients.GitHubClient{BaseURL: ts.URL, Client: &http.Client{}}
	url := gitLink

	_, err := client.GetRepoUpdatedAt(url)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "failed to send request")
}

func TestGitHubClient_GetRepoUpdatedAt_HTTPError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
	}))
	defer ts.Close()

	client := clients.GitHubClient{BaseURL: ts.URL, Client: &http.Client{}}
	url := gitLink

	_, err := client.GetRepoUpdatedAt(url)

	assert.Error(t, err)
	assert.Contains(t, err.Error(), "unexpected status code: 404")
}
