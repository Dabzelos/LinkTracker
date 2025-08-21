package server

import (
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"strings"
	"time"

	myErr "LinkTracker/internal/domain/error"
	"LinkTracker/internal/domain/repository"
	"LinkTracker/internal/domain/schemas"
)

type ScrapperServer struct {
	logger     *slog.Logger
	server     *http.Server
	Repository repository.Repo
}

func NewScrapperServer(baseURL string, store repository.Repo, logger *slog.Logger) *ScrapperServer {
	mux := http.NewServeMux()

	server := &ScrapperServer{
		Repository: store,
		logger:     logger,
	}

	mux.HandleFunc("POST /tg-chat/{id}", server.registerChat)
	mux.HandleFunc("DELETE /tg-chat/{id}", server.deleteChat)
	mux.HandleFunc("GET /links", server.getAllLinks)
	mux.HandleFunc("POST /links", server.AddLink)
	mux.HandleFunc("DELETE /links", server.DeleteLink)

	server.server = &http.Server{
		Addr:              baseURL,
		Handler:           mux,
		ReadHeaderTimeout: 1 * time.Second,
	}

	return server
}
func (s *ScrapperServer) Start() (err error) {
	return s.server.ListenAndServe()
}

func (s *ScrapperServer) registerChat(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	parts := strings.Split(path, "/")

	if len(parts) != 3 {
		s.sendErrorResponse(w, "Invalid path", http.StatusBadRequest, "BadRequest", "Invalid path format")
		return
	}

	idStr := parts[2]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		s.sendErrorResponse(w, "Invalid chat ID", http.StatusBadRequest, "BadRequest", "Chat ID must be a number")
		return
	}

	err = s.Repository.RegisterChat(id)
	if err != nil {
		return
	}

	w.WriteHeader(http.StatusOK)

	_, err = w.Write([]byte("Chat registered\n"))
	if err != nil {
		s.logger.Error("Failed to write response", slog.String("err", err.Error()))
	}
}

func (s *ScrapperServer) deleteChat(w http.ResponseWriter, r *http.Request) {
	path := r.URL.Path
	parts := strings.Split(path, "/")

	if len(parts) != 3 {
		s.sendErrorResponse(w, "Invalid path", http.StatusBadRequest, "BadRequest", "Invalid path format")
		return
	}

	idStr := parts[2]

	id, err := strconv.ParseInt(idStr, 10, 64)
	if err != nil {
		s.sendErrorResponse(w, "Invalid chat ID", http.StatusBadRequest, "BadRequest", "Chat ID must be a number")
		return
	}

	if err := s.Repository.DeleteChat(id); err != nil {
		s.logger.Error("Failed to delete chat", slog.String("err", err.Error()))
		s.sendErrorResponse(w, err.Error(), http.StatusNotFound, "NotFound", err.Error())

		return
	}

	w.WriteHeader(http.StatusOK)

	_, err = w.Write([]byte("Chat deleted"))
	if err != nil {
		s.logger.Error("Scrapper Server Failed to write response", slog.String("err", err.Error()))
	}
}

func (s *ScrapperServer) getAllLinks(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.Header.Get("id"), 10, 64)
	if err != nil {
		s.logger.Error("Failed to get links", slog.String("err", err.Error()))
		s.sendErrorResponse(w, "Invalid chat ID", http.StatusBadRequest, "BadRequest", "Chat ID must be a number")

		return
	}

	links, err := s.Repository.GetLinks(id)
	if err != nil {
		s.logger.Error("Failed to get links", slog.String("err", err.Error()))

		s.sendErrorResponse(w, err.Error(), http.StatusNotFound, "NotFound", err.Error())

		return
	}

	req := schemas.ListLinksResponse{
		Links: links,
		Size:  int32(len(links)), //nolint:gosec // G115: API предпологает size int32
	}

	w.Header().Set("Content-Type", "application/json")

	err = json.NewEncoder(w).Encode(req)
	if err != nil {
		s.logger.Error("Scrapper Server Failed to write response", slog.String("err", err.Error()))
	}
}

func (s *ScrapperServer) AddLink(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.Header.Get("id"), 10, 64)
	if err != nil {
		s.sendErrorResponse(w, "Invalid chat ID", http.StatusBadRequest, "BadRequest", "Chat ID must be a number")
		return
	}

	var req schemas.AddLinkRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendErrorResponse(w, "Invalid JSON", http.StatusBadRequest, "BadRequest", "Invalid JSON format in request body")
		return
	}

	link := schemas.LinkData(req)

	err = s.Repository.AddLink(id, link)
	if err != nil {
		s.sendErrorResponse(w, "Duplicate Link", http.StatusBadRequest, "BadRequest", "Duplicate Link")
		return
	}

	resp := schemas.LinkResponse{
		ID:   id,
		Link: link,
	}

	w.WriteHeader(http.StatusOK)

	err = json.NewEncoder(w).Encode(resp)
	if err != nil {
		s.logger.Error("Scrapper Server Failed to write response", slog.String("err", err.Error()))
	}
}

func (s *ScrapperServer) DeleteLink(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.ParseInt(r.Header.Get("id"), 10, 64)
	if err != nil {
		s.sendErrorResponse(w, "Invalid chat ID", http.StatusBadRequest, "BadRequest", "Chat ID must be a number")
		return
	}

	var req schemas.RemoveLinkRequest
	if err = json.NewDecoder(r.Body).Decode(&req); err != nil {
		s.sendErrorResponse(w, "Invalid JSON", http.StatusBadRequest, "BadRequest", "Invalid JSON format in request body")
		return
	}

	err = s.Repository.DeleteLink(id, req.Link)
	if err != nil {
		if errors.Is(err, myErr.ErrLinkNotFound{}) {
			s.sendErrorResponse(w, err.Error(), http.StatusNotFound, "Link NotFound", err.Error())
		}

		s.sendErrorResponse(w, err.Error(), http.StatusInternalServerError, "InternalServerError", err.Error())

		return
	}

	w.WriteHeader(http.StatusOK)
}

func (s *ScrapperServer) sendErrorResponse(w http.ResponseWriter, description string, statusCode int, exceptionName,
	exceptionMessage string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)

	err := json.NewEncoder(w).Encode(schemas.APIErrorResponse{
		Description:      description,
		Code:             fmt.Sprintf("%d", statusCode),
		ExceptionName:    exceptionName,
		ExceptionMessage: exceptionMessage,
		Stacktrace:       []string{},
	})
	if err != nil {
		s.logger.Error("Scrapper Server Failed to write error response", slog.String("err", err.Error()))
	}
}
