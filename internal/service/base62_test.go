package service_test

import (
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/seyoung/url-shortener/internal/domain"
	"github.com/seyoung/url-shortener/internal/service"
)

func TestBase62Codec_EncodeRejectsNegativeID(t *testing.T) {
	codec := service.NewBase62Codec()
	_, err := codec.Encode(-1)
	require.ErrorIs(t, err, domain.ErrInvalidID)
}
