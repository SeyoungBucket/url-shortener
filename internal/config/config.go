package config

import (
	"fmt"
	"os"
	"strconv"
	"time"
)

type Config struct {
	Server    ServerConfig
	Redis     RedisConfig
	RateLimit RateLimitConfig
	Pregen    PregenConfig
	Sharding  ShardingConfig
	Log       LogConfig
}

type ServerConfig struct {
	Address         string
	BaseURL         string
	ShutdownTimeout time.Duration
}

type RedisConfig struct {
	Addr       string
	MasterName string
	Password   string
	DB         int
	KeyPrefix  string
	PoolSize   int
}

type RateLimitConfig struct {
	PostPerMinute int
}

type PregenConfig struct {
	Enabled         bool
	TargetSize      int
	RefillThreshold int
}

type ShardingConfig struct {
	Enabled bool
	Count   int
}

type LogConfig struct {
	Level string
}

func Load() (Config, error) {
	var cfg Config

	cfg.Server.Address = getenv("SERVER_ADDRESS", ":8080")
	cfg.Server.BaseURL = getenv("SERVER_BASE_URL", "http://localhost:8080")

	shutdownTimeout, err := getenvDuration("SERVER_SHUTDOWN_TIMEOUT", 30*time.Second)
	if err != nil {
		return Config{}, fmt.Errorf("parse SERVER_SHUTDOWN_TIMEOUT: %w", err)
	}
	cfg.Server.ShutdownTimeout = shutdownTimeout

	cfg.Redis.Addr = getenv("REDIS_ADDR", "127.0.0.1:6379")
	cfg.Redis.MasterName = getenv("REDIS_MASTER_NAME", "mymaster")
	cfg.Redis.Password = os.Getenv("REDIS_PASSWORD")
	cfg.Redis.KeyPrefix = getenv("REDIS_KEY_PREFIX", "urlshortener")

	redisDB, err := getenvInt("REDIS_DB", 0)
	if err != nil {
		return Config{}, fmt.Errorf("parse REDIS_DB: %w", err)
	}
	cfg.Redis.DB = redisDB

	redisPoolSize, err := getenvInt("REDIS_POOL_SIZE", 20)
	if err != nil {
		return Config{}, fmt.Errorf("parse REDIS_POOL_SIZE: %w", err)
	}
	cfg.Redis.PoolSize = redisPoolSize

	rateLimit, err := getenvInt("RATE_LIMIT_POST_PER_MIN", 100)
	if err != nil {
		return Config{}, fmt.Errorf("parse RATE_LIMIT_POST_PER_MIN: %w", err)
	}
	cfg.RateLimit.PostPerMinute = rateLimit

	pregenEnabled, err := getenvBool("PREGEN_POOL_ENABLED", true)
	if err != nil {
		return Config{}, fmt.Errorf("parse PREGEN_POOL_ENABLED: %w", err)
	}
	cfg.Pregen.Enabled = pregenEnabled

	targetSize, err := getenvInt("PREGEN_POOL_TARGET_SIZE", 10000)
	if err != nil {
		return Config{}, fmt.Errorf("parse PREGEN_POOL_TARGET_SIZE: %w", err)
	}
	cfg.Pregen.TargetSize = targetSize

	refillThreshold, err := getenvInt("PREGEN_POOL_REFILL_THRESHOLD", 3000)
	if err != nil {
		return Config{}, fmt.Errorf("parse PREGEN_POOL_REFILL_THRESHOLD: %w", err)
	}
	cfg.Pregen.RefillThreshold = refillThreshold

	shardingEnabled, err := getenvBool("SHARDING_ENABLED", false)
	if err != nil {
		return Config{}, fmt.Errorf("parse SHARDING_ENABLED: %w", err)
	}
	cfg.Sharding.Enabled = shardingEnabled

	shardCount, err := getenvInt("SHARD_COUNT", 1)
	if err != nil {
		return Config{}, fmt.Errorf("parse SHARD_COUNT: %w", err)
	}
	cfg.Sharding.Count = shardCount

	cfg.Log.Level = getenv("LOG_LEVEL", "info")

	return cfg, nil
}

func getenv(key, defaultValue string) string {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue
	}
	return value
}

func getenvInt(key string, defaultValue int) (int, error) {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.Atoi(value)
	if err != nil {
		return 0, err
	}
	return parsed, nil
}

func getenvBool(key string, defaultValue bool) (bool, error) {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return false, err
	}
	return parsed, nil
}

func getenvDuration(key string, defaultValue time.Duration) (time.Duration, error) {
	value := os.Getenv(key)
	if value == "" {
		return defaultValue, nil
	}
	parsed, err := time.ParseDuration(value)
	if err != nil {
		return 0, err
	}
	return parsed, nil
}
