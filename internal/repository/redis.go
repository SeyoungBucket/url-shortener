package repository

import (
	"context"
	"io"
	"log/slog"

	"github.com/redis/go-redis/v9"

	"github.com/seyoung/url-shortener/internal/domain"
)

type RedisURLRepository struct {
	client    redis.UniversalClient
	logger    *slog.Logger
	keyPrefix string
}

var _ domain.URLRepository = (*RedisURLRepository)(nil)

func NewRedisURLRepository(client redis.UniversalClient, logger *slog.Logger, keyPrefix string) *RedisURLRepository {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if keyPrefix == "" {
		keyPrefix = "urlshortener"
	}

	return &RedisURLRepository{
		client:    client,
		logger:    logger,
		keyPrefix: keyPrefix,
	}
}

func (r *RedisURLRepository) ReserveNextID(ctx context.Context) (int64, error) {
	_ = ctx
	return 0, domain.ErrNotImplemented
}

func (r *RedisURLRepository) Save(ctx context.Context, shortenedURL domain.ShortenedURL) error {
	_ = ctx
	_ = shortenedURL
	return domain.ErrNotImplemented
}

func (r *RedisURLRepository) FindByCode(ctx context.Context, shortCode string) (domain.ShortenedURL, error) {
	_ = ctx
	_ = shortCode
	return domain.ShortenedURL{}, domain.ErrNotImplemented
}
