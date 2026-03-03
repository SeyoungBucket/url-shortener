package domain

import (
	"context"
	"time"
)

type ShortenedURL struct {
	ShortCode   string
	OriginalURL string
	CreatedAt   time.Time
	ExpiresAt   *time.Time
	Hits        int64
}

type URLRepository interface {
	ReserveNextID(ctx context.Context) (int64, error)
	Save(ctx context.Context, shortenedURL ShortenedURL) error
	FindByCode(ctx context.Context, shortCode string) (ShortenedURL, error)
	PopPregenCode(ctx context.Context) (string, error)
	PushPregenCodes(ctx context.Context, codes []string) error
	PoolSize(ctx context.Context) (int64, error)
}

type Base62Encoder interface {
	Encode(id int64) (string, error)
	Decode(code string) (int64, error)
}
