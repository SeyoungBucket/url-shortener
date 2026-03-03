package service

import "github.com/seyoung/url-shortener/internal/domain"

const (
	base62Alphabet = "0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ"
	defaultCodeLen = 7
)

type Base62Codec struct {
	minLen int
}

var _ domain.Base62Encoder = (*Base62Codec)(nil)

func NewBase62Codec() *Base62Codec {
	return &Base62Codec{minLen: defaultCodeLen}
}

func (c *Base62Codec) Encode(id int64) (string, error) {
	if id < 0 {
		return "", domain.ErrInvalidID
	}
	return "", domain.ErrNotImplemented
}

func (c *Base62Codec) Decode(code string) (int64, error) {
	if code == "" {
		return 0, domain.ErrInvalidCode
	}
	return 0, domain.ErrNotImplemented
}
