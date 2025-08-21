package server_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/stretchr/testify/assert"

	myErr "LinkTracker/internal/domain/error"
	"LinkTracker/internal/domain/repository/mocks"
	"LinkTracker/internal/domain/schemas"
	"LinkTracker/internal/infrastructure/server"
)

// Тест на корректное добавление ссылки.
func TestAddLink_Success(t *testing.T) {
	mockStore := mocks.NewRepo(t)
	server := server.NewScrapperServer(":8080", mockStore, slog.Default())

	validLink := schemas.LinkData{
		Link:    "https://example.com",
		Tags:    []string{"test"},
		Filters: []string{},
	}

	mockStore.On("AddLink", int64(123), validLink).Return(nil)

	reqBody, _ := json.Marshal(validLink)
	req := httptest.NewRequest("POST", "/links", bytes.NewBuffer(reqBody))
	req.Header.Set("id", "123")

	w := httptest.NewRecorder()

	server.AddLink(w, req)

	assert.Equal(t, http.StatusOK, w.Code, "Неверный статус код")

	var resp schemas.LinkResponse
	err := json.NewDecoder(w.Body).Decode(&resp)
	assert.Nil(t, err, "Ошибка декодирования ответа")
	assert.Equal(t, validLink.Link, resp.Link.Link, "Неверная ссылка в ответе")

	mockStore.AssertCalled(t, "AddLink", int64(123), validLink)
}

// Тесты на не корректное добавление ссылки.
func TestAddLink_InvalidId(t *testing.T) {
	mockStore := mocks.NewRepo(t)
	server := server.NewScrapperServer(":8080", mockStore, slog.Default())

	validLink := schemas.LinkData{
		Link:    "https://example.com",
		Tags:    []string{"test"},
		Filters: []string{},
	}

	reqBody, _ := json.Marshal(validLink)
	req := httptest.NewRequest("POST", "/links", bytes.NewBuffer(reqBody))
	req.Header.Set("id", "INVALID_ID")

	w := httptest.NewRecorder()

	server.AddLink(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code, "Неверный статус код")

	var resp schemas.APIErrorResponse
	err := json.NewDecoder(w.Body).Decode(&resp)
	assert.Nil(t, err, "Ошибка декодирования ответа")
	assert.Equal(t, resp.Description, "Invalid chat ID", "Неверная ссылка в ответе")
}

// Тесты на добавление дупликата.
func TestAddLink_Duplicate(t *testing.T) {
	mockStore := mocks.NewRepo(t)
	server := server.NewScrapperServer(":8080", mockStore, slog.Default())

	validLink := schemas.LinkData{
		Link:    "https://example.com",
		Tags:    []string{"test"},
		Filters: []string{},
	}

	mockStore.On("AddLink", int64(123), validLink).Return(myErr.DuplicateLink{})

	reqBody, _ := json.Marshal(validLink)
	req := httptest.NewRequest("POST", "/links", bytes.NewBuffer(reqBody))
	req.Header.Set("id", "123")

	w := httptest.NewRecorder()

	server.AddLink(w, req)

	assert.Equal(t, http.StatusBadRequest, w.Code, "Неверный статус код")

	var resp schemas.APIErrorResponse
	err := json.NewDecoder(w.Body).Decode(&resp)
	assert.Nil(t, err, "Ошибка декодирования ответа")
	assert.Equal(t, resp.Description, "Duplicate Link", "Добавление дупликата")

	mockStore.AssertCalled(t, "AddLink", int64(123), validLink)
}

func TestDeleteLink_HappyPath(t *testing.T) {
	mockStore := mocks.NewRepo(t)
	server := server.NewScrapperServer(":8080", mockStore, slog.Default())

	deletedLink := schemas.LinkData{
		Link:    "https://example.com",
		Tags:    []string{"test"},
		Filters: []string{},
	}

	mockStore.On("DeleteLink", int64(123), deletedLink.Link).Return(nil)

	reqBody, _ := json.Marshal(schemas.RemoveLinkRequest{Link: deletedLink.Link})
	req := httptest.NewRequest("DELETE", "/links", bytes.NewBuffer(reqBody))
	req.Header.Set("id", "123")

	w := httptest.NewRecorder()
	server.DeleteLink(w, req)

	assert.Equal(t, http.StatusOK, w.Code, "Неверный статус код")
	mockStore.AssertExpectations(t)
}
