# URL Shortener (Architecture + Scaffolding)

This repository contains the design and scaffold for a production-oriented URL Shortener service.
Phase 1 focuses on architecture, package boundaries, and compile-safe interfaces/stubs.

## Highlights

- Go 1.22+
- Clean Architecture layering (`domain -> service -> repository -> handler`)
- Redis-based storage and ID generation
- Deterministic short code strategy (`INCR + Base62`, padded to 7 chars)
- Fault-tolerant topology plan (LB + Redis Sentinel)

See `ARCHITECTURE.md` for the full system design.

## Tech Stack

- HTTP Router: `github.com/go-chi/chi/v5`
- Redis Client: `github.com/redis/go-redis/v9`
- Logging: Go standard library `log/slog`
- Testing: `testing` + `github.com/stretchr/testify`

## Prerequisites

- Go 1.22 or newer
- Redis (optional for local scaffold run; required for full implementation)

## Getting Started

1) Copy environment template:

```bash
cp .env.example .env
```

2) Build all packages:

```bash
make build
```

3) Run the scaffold server:

```bash
make run
```

4) Run tests (stub tests in this phase):

```bash
make test
```

## API (Planned Contract)

### Create short URL

```bash
curl -i -X POST http://localhost:8080/api/shorten \
  -H "Content-Type: application/json" \
  -d '{"url":"https://example.com/articles/go"}'
```

Expected contract response:

```json
{
  "short_code": "0000aZ1",
  "short_url": "http://localhost:8080/0000aZ1"
}
```

### Redirect

```bash
curl -i http://localhost:8080/0000aZ1
```

Expected behavior: `301 Moved Permanently` with `Location` header.

### Health and readiness

```bash
curl -i http://localhost:8080/health
curl -i http://localhost:8080/ready
```

## Configuration

All variables are documented in `.env.example`.

| Variable | Default | Description |
| --- | --- | --- |
| `SERVER_ADDRESS` | `:8080` | HTTP listen address |
| `SERVER_BASE_URL` | `http://localhost:8080` | Base URL used to build returned short URL |
| `SERVER_SHUTDOWN_TIMEOUT` | `30s` | Graceful shutdown timeout |
| `REDIS_ADDR` | `127.0.0.1:6379` | Redis endpoint |
| `REDIS_MASTER_NAME` | `mymaster` | Sentinel master name |
| `REDIS_PASSWORD` | empty | Redis password |
| `REDIS_DB` | `0` | Redis logical database |
| `REDIS_KEY_PREFIX` | `urlshortener` | Prefix for all service keys |
| `REDIS_POOL_SIZE` | `20` | Redis client pool size |
| `RATE_LIMIT_POST_PER_MIN` | `100` | POST requests per minute per IP |
| `PREGEN_POOL_ENABLED` | `true` | Enable pre-generated code pool mode |
| `PREGEN_POOL_TARGET_SIZE` | `10000` | Pool refill target |
| `PREGEN_POOL_REFILL_THRESHOLD` | `3000` | Trigger refill below this value |
| `SHARDING_ENABLED` | `false` | Enable parity-based sharding strategy |
| `SHARD_COUNT` | `1` | Number of active shards |
| `LOG_LEVEL` | `info` | Logger level |

## Project Structure

```text
url-shortener/
  cmd/server/main.go
  internal/config/
  internal/domain/
  internal/service/
  internal/repository/
  internal/handler/
  internal/middleware/
  docker/
  scripts/
```

## Current Phase Notes

- Interfaces and stubs compile.
- Functional logic is intentionally not implemented in this phase.
- Docker assets are placeholders for Phase 2.
