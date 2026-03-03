package service_test

import (
	"context"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/seyoung/url-shortener/internal/domain"
	"github.com/seyoung/url-shortener/internal/service"
)

type noopRepository struct{}

func (noopRepository) ReserveNextID(context.Context) (int64, error) {
	return 0, nil
}

func (noopRepository) Save(context.Context, domain.ShortenedURL) error {
	return nil
}

func (noopRepository) FindByCode(context.Context, string) (domain.ShortenedURL, error) {
	return domain.ShortenedURL{}, domain.ErrNotFound
}

func TestShortenerService_CreateRequiresURL(t *testing.T) {
	svc := service.NewShortenerService(noopRepository{}, service.NewBase62Codec(), nil, "http://localhost:8080")
	_, err := svc.Create(context.Background(), service.CreateShortURLRequest{OriginalURL: ""})
	require.ErrorIs(t, err, domain.ErrInvalidURL)
}
