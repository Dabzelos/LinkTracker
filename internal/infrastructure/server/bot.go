package server

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"time"

	"LinkTracker/internal/domain/schemas"
)

type UpdateHandler interface {
	HandleLinksUpdate(response *schemas.LinkUpdateResponse)
}

// BotServer - структура для HTTP-сервера бота.
type BotServer struct {
	baseURL       string
	updateHandler UpdateHandler
	server        *http.Server
	logger        *slog.Logger
}

// NewBotServer создает новый экземпляр BotServer.
func NewBotServer(baseURL string, logger *slog.Logger, handler UpdateHandler) *BotServer {
	s := &BotServer{
		updateHandler: handler,
		logger:        logger,
		baseURL:       baseURL,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("POST /updates", s.handleUpdates)

	s.server = &http.Server{
		Addr:              baseURL,
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
	}

	return s
}

// Start запускает HTTP-сервер.
func (s *BotServer) Start() error {
	return s.server.ListenAndServe()
}

// handleUpdates обрабатывает POST-запросы на енд поинт /updates.
func (s *BotServer) handleUpdates(w http.ResponseWriter, r *http.Request) {
	var update schemas.LinkUpdateResponse

	err := json.NewDecoder(r.Body).Decode(&update)
	if err != nil {
		s.logger.Error("Bot Server Failed to decode request", slog.String("err", err.Error()))
		w.WriteHeader(http.StatusBadRequest)

		err := json.NewEncoder(w).Encode(schemas.APIErrorResponse{
			Description:      "Invalid JSON",
			Code:             "400",
			ExceptionName:    "BadRequest",
			ExceptionMessage: err.Error(),
			Stacktrace:       []string{},
		})
		if err != nil {
			s.logger.Error("Bot Server Failed to write error response", slog.String("err", err.Error()))
		}

		return
	}

	if update.URL == "" {
		w.WriteHeader(http.StatusBadRequest)

		err := json.NewEncoder(w).Encode(schemas.APIErrorResponse{
			Description:      "URL is required",
			Code:             "400",
			ExceptionName:    "BadRequest",
			ExceptionMessage: "URL cannot be empty",
			Stacktrace:       []string{},
		})
		if err != nil {
			s.logger.Error("Bot Server Failed to write error response", slog.String("err", err.Error()))
		}

		return
	}

	w.WriteHeader(http.StatusOK)

	s.updateHandler.HandleLinksUpdate(&update)

	_, err = w.Write([]byte("Update processed"))
	if err != nil {
		s.logger.Error("Bot Server Failed to write response", slog.String("err", err.Error()))
	}
}
