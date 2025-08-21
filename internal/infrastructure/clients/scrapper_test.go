package clients_test

import (
	"encoding/json"
	"fmt"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	myErr "LinkTracker/internal/domain/error"
	"LinkTracker/internal/domain/schemas"
	"LinkTracker/internal/infrastructure/clients"
)

const exampleLink = "https://example.link"

func TestScrapperClient_AddLink_Success(t *testing.T) {
	link := schemas.LinkData{
		Link:    exampleLink,
		Tags:    nil,
		Filters: nil,
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/links", r.URL.Path)
		assert.Equal(t, "POST", r.Method)

		response := schemas.LinkResponse{ID: 1, Link: link}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	resp, err := client.AddLink(123, schemas.AddLinkRequest(link))

	assert.NoError(t, err)
	assert.Equal(t, link, resp.Link)
}

func TestScrapperClient_AddLink_DuplicateError(t *testing.T) {
	link := schemas.LinkData{
		Link:    exampleLink,
		Tags:    nil,
		Filters: nil,
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(schemas.APIErrorResponse{
			Description: "Duplicate Link",
			Code:        "400",
		})
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	_, err := client.AddLink(123, schemas.AddLinkRequest(link))

	assert.ErrorAs(t, err, &myErr.DuplicateLink{})
}

func TestScrapperClient_AddLink_DecodeError(t *testing.T) {
	link := schemas.LinkData{
		Link:    exampleLink,
		Tags:    nil,
		Filters: nil,
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{invalid json}"))
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	_, err := client.AddLink(123, schemas.AddLinkRequest(link))

	assert.ErrorContains(t, err, "failed to decode response")
}

func TestScrapperClient_NetworkError(t *testing.T) {
	link := schemas.LinkData{
		Link:    exampleLink,
		Tags:    nil,
		Filters: nil,
	}

	ts := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	_, err := client.AddLink(123, schemas.AddLinkRequest(link))

	assert.ErrorContains(t, err, "failed to send request")
}

func TestScrapperClient_DeleteLink_Success(t *testing.T) {
	link := schemas.LinkData{
		Link:    exampleLink,
		Tags:    nil,
		Filters: nil,
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/links", r.URL.Path)
		assert.Equal(t, "DELETE", r.Method)

		response := schemas.LinkResponse{ID: 1, Link: link}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	err := client.DeleteLink(123, schemas.RemoveLinkRequest{Link: link.Link})

	assert.NoError(t, err)
}

func TestScrapperClient_DeleteLink_NotFoundError(t *testing.T) {
	link := exampleLink

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(schemas.APIErrorResponse{
			Description: "Link not found",
			Code:        "404",
		})
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	err := client.DeleteLink(123, schemas.RemoveLinkRequest{Link: link})

	expectedErr := fmt.Errorf("API error: Link not found (code: 404)")
	assert.EqualError(t, err, expectedErr.Error())
}

func TestScrapperClient_DeleteLink_BadRequestError(t *testing.T) {
	link := exampleLink

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_ = json.NewEncoder(w).Encode(schemas.APIErrorResponse{
			Description: "Invalid request",
			Code:        "400",
		})
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	err := client.DeleteLink(123, schemas.RemoveLinkRequest{Link: link})

	expectedErr := fmt.Errorf("API error: Invalid request (code: 400)")
	assert.EqualError(t, err, expectedErr.Error())
}

func TestScrapperClient_DeleteLink_DecodeError(t *testing.T) {
	link := exampleLink

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusBadRequest)
		_, _ = w.Write([]byte("{invalid json}"))
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	err := client.DeleteLink(123, schemas.RemoveLinkRequest{Link: link})

	assert.Error(t, err, "failed to decode error response")
}

func TestScrapperClient_DeleteLink_NetworkError(t *testing.T) {
	link := exampleLink

	ts := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	err := client.DeleteLink(123, schemas.RemoveLinkRequest{Link: link})

	assert.ErrorContains(t, err, "failed to send request")
}

func TestScrapperClient_RegisterChat_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/tg-chat/123", r.URL.Path)
		assert.Equal(t, "POST", r.Method)

		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	err := client.RegisterChat(123)

	assert.NoError(t, err)
}

func TestScrapperClient_RegisterChat_NotFoundError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(schemas.APIErrorResponse{
			Description: "Invalid request",
			Code:        "400",
		})
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	err := client.RegisterChat(123)

	expectedErr := fmt.Errorf("API error: Invalid request (code: 400)")
	assert.EqualError(t, err, expectedErr.Error())
}

func TestScrapperClient_RegisterChat_NetworkError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	err := client.RegisterChat(123)

	assert.ErrorContains(t, err, "failed to send request")
}

func TestScrapperClient_DeleteChat_Success(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/tg-chat/123", r.URL.Path)
		assert.Equal(t, "DELETE", r.Method)

		w.WriteHeader(http.StatusOK)
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	err := client.DeleteChat(123)

	assert.NoError(t, err)
}

func TestScrapperClient_DeleteChat_NotFoundError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusNotFound)
		_ = json.NewEncoder(w).Encode(schemas.APIErrorResponse{
			Description: "Chat not found",
			Code:        "404",
		})
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	err := client.DeleteChat(123)

	expectedErr := fmt.Errorf("API error: Chat not found (code: 404)")
	assert.EqualError(t, err, expectedErr.Error())
}

func TestScrapperClient_DeleteChat_NetworkError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	err := client.DeleteChat(123)

	assert.ErrorContains(t, err, "failed to send request")
}

func TestScrapperClient_GetAllLinks_Success(t *testing.T) {
	links := []schemas.LinkData{
		{Link: exampleLink, Tags: nil, Filters: nil},
		{Link: exampleLink, Tags: nil, Filters: nil},
	}

	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/links", r.URL.Path)
		assert.Equal(t, "GET", r.Method)
		assert.Equal(t, "123", r.Header.Get("id"))

		response := schemas.ListLinksResponse{Links: links}

		w.WriteHeader(http.StatusOK)
		_ = json.NewEncoder(w).Encode(response)
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	resp, err := client.GetAllLinks(123)

	assert.NoError(t, err)
	assert.Equal(t, links, resp.Links)
}

func TestScrapperClient_GetAllLinks_DecodeError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte("{invalid json}"))
	}))
	defer ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	_, err := client.GetAllLinks(123)

	assert.ErrorContains(t, err, "failed to decode response")
}

func TestScrapperClient_GetAllLinks_NetworkError(t *testing.T) {
	ts := httptest.NewServer(http.HandlerFunc(func(_ http.ResponseWriter, _ *http.Request) {}))
	ts.Close()

	client := clients.NewScrapperClient(ts.URL)
	_, err := client.GetAllLinks(123)

	assert.ErrorContains(t, err, "failed to send request")
}
