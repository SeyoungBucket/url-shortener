package domain

import "errors"

var (
	ErrNotFound       = errors.New("short code not found")
	ErrInvalidURL     = errors.New("invalid url")
	ErrInvalidCode    = errors.New("invalid short code")
	ErrInvalidID      = errors.New("invalid id")
	ErrRateLimited    = errors.New("rate limited")
	ErrNotImplemented = errors.New("not implemented")
)
