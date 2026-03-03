package service

import (
	"context"
	"io"
	"log/slog"
	"strings"

	"github.com/seyoung/url-shortener/internal/domain"
)

type ShortenerService struct {
	repo    domain.URLRepository
	encoder domain.Base62Encoder
	logger  *slog.Logger
	baseURL string
}

type CreateShortURLRequest struct {
	OriginalURL string
}

type CreateShortURLResponse struct {
	ShortCode   string
	ShortURL    string
	OriginalURL string
}

func NewShortenerService(repo domain.URLRepository, encoder domain.Base62Encoder, logger *slog.Logger, baseURL string) *ShortenerService {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	return &ShortenerService{
		repo:    repo,
		encoder: encoder,
		logger:  logger,
		baseURL: strings.TrimRight(baseURL, "/"),
	}
}

func (s *ShortenerService) Create(ctx context.Context, req CreateShortURLRequest) (CreateShortURLResponse, error) {
	_ = ctx
	if strings.TrimSpace(req.OriginalURL) == "" {
		return CreateShortURLResponse{}, domain.ErrInvalidURL
	}
	return CreateShortURLResponse{}, domain.ErrNotImplemented
}

func (s *ShortenerService) Resolve(ctx context.Context, shortCode string) (domain.ShortenedURL, error) {
	_ = ctx
	if strings.TrimSpace(shortCode) == "" {
		return domain.ShortenedURL{}, domain.ErrInvalidCode
	}
	return domain.ShortenedURL{}, domain.ErrNotImplemented
}
