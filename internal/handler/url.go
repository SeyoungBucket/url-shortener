package handler

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"

	"github.com/go-chi/chi/v5"

	"github.com/seyoung/url-shortener/internal/domain"
	"github.com/seyoung/url-shortener/internal/service"
)

type Shortener interface {
	Create(ctx context.Context, req service.CreateShortURLRequest) (service.CreateShortURLResponse, error)
	Resolve(ctx context.Context, shortCode string) (domain.ShortenedURL, error)
}

type URLHandler struct {
	service Shortener
	logger  *slog.Logger
}

type shortenRequest struct {
	URL string `json:"url"`
}

type shortenResponse struct {
	ShortCode   string `json:"short_code"`
	ShortURL    string `json:"short_url"`
	OriginalURL string `json:"original_url"`
}

type errorResponse struct {
	Error apiError `json:"error"`
}

type apiError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}

func NewURLHandler(shortener Shortener, logger *slog.Logger) *URLHandler {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &URLHandler{service: shortener, logger: logger}
}

func (h *URLHandler) Shorten(w http.ResponseWriter, r *http.Request) {
	_ = r
	writeJSON(w, http.StatusNotImplemented, errorResponse{Error: apiError{
		Code:    "not_implemented",
		Message: "shorten endpoint scaffold: implementation deferred",
	}})
}

func (h *URLHandler) Redirect(w http.ResponseWriter, r *http.Request) {
	_ = chi.URLParam(r, "short_code")
	writeJSON(w, http.StatusNotImplemented, errorResponse{Error: apiError{
		Code:    "not_implemented",
		Message: "redirect endpoint scaffold: implementation deferred",
	}})
}

func writeJSON(w http.ResponseWriter, statusCode int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	_ = json.NewEncoder(w).Encode(payload)
}
