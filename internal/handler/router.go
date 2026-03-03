package handler

import (
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/seyoung/url-shortener/internal/config"
	appmw "github.com/seyoung/url-shortener/internal/middleware"
)

func NewRouter(urlHandler *URLHandler, healthHandler *HealthHandler, logger *slog.Logger, postRateLimitPerMin ...int) http.Handler {
	if logger == nil {
		logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}
	if urlHandler == nil {
		urlHandler = NewURLHandler(nil, logger)
	}
	if healthHandler == nil {
		healthHandler = NewHealthHandler(nil)
	}

	r := chi.NewRouter()
	r.Use(appmw.Recoverer(logger))
	r.Use(appmw.RequestLogger(logger))

	postLimiter := appmw.NewRateLimiter(resolvePostRateLimit(postRateLimitPerMin), time.Minute, logger)

	r.Get("/health", healthHandler.Liveness)
	r.Get("/ready", healthHandler.Readiness)
	r.Route("/api", func(api chi.Router) {
		api.With(postLimiter.Handler).Post("/shorten", urlHandler.Shorten)
	})
	r.Get("/{short_code}", urlHandler.Redirect)

	return r
}

func resolvePostRateLimit(overrides []int) int {
	if len(overrides) > 0 && overrides[0] > 0 {
		return overrides[0]
	}

	cfg, err := config.Load()
	if err != nil {
		return 0
	}

	if cfg.RateLimit.PostPerMinute <= 0 {
		return 0
	}

	return cfg.RateLimit.PostPerMinute
}
