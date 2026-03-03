package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/redis/go-redis/v9"

	"github.com/seyoung/url-shortener/internal/config"
	"github.com/seyoung/url-shortener/internal/handler"
	"github.com/seyoung/url-shortener/internal/repository"
	"github.com/seyoung/url-shortener/internal/service"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		slog.Error("failed to load configuration", "error", err)
		os.Exit(1)
	}

	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	redisClient := redis.NewUniversalClient(&redis.UniversalOptions{
		Addrs:      []string{cfg.Redis.Addr},
		MasterName: cfg.Redis.MasterName,
		Password:   cfg.Redis.Password,
		DB:         cfg.Redis.DB,
		PoolSize:   cfg.Redis.PoolSize,
	})

	urlRepo := repository.NewRedisURLRepository(redisClient, logger, cfg.Redis.KeyPrefix)
	encoder := service.NewBase62Codec()
	shortener := service.NewShortenerService(urlRepo, encoder, logger, cfg.Server.BaseURL)

	urlHandler := handler.NewURLHandler(shortener, logger)
	healthHandler := handler.NewHealthHandler(func(ctx context.Context) error {
		return redisClient.Ping(ctx).Err()
	})

	r := handler.NewRouter(urlHandler, healthHandler, logger)
	server := &http.Server{
		Addr:              cfg.Server.Address,
		Handler:           r,
		ReadHeaderTimeout: 5 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), syscall.SIGINT, syscall.SIGTERM)
	defer stop()

	go func() {
		<-ctx.Done()
		shutdownCtx, cancel := context.WithTimeout(context.Background(), cfg.Server.ShutdownTimeout)
		defer cancel()
		_ = server.Shutdown(shutdownCtx)
		_ = redisClient.Close()
	}()

	logger.Info("starting url-shortener server", "addr", cfg.Server.Address)
	if err := server.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		logger.Error("server failed", "error", err)
		os.Exit(1)
	}
}
