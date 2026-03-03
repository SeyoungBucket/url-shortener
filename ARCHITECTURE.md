# URL Shortener Architecture

## 1. System Overview

This document defines the production architecture for a high-throughput URL Shortener service.
The current phase is design and scaffolding only; production behaviors are specified here and
represented in code as interfaces and stubs.

### 1.1 Goals

- Provide a simple write API for creating short URLs.
- Provide a very fast redirect read path with low latency.
- Keep operational complexity low while retaining clear scaling and failover paths.
- Preserve clean separation of concerns using layered architecture.

### 1.2 Design Philosophy

- Prefer deterministic, collision-free code generation over random retries.
- Keep dependencies minimal and idiomatic for Go.
- Use Redis for direct key-value access and predictable O(1) lookup patterns.
- Start simple (single shard) and add throughput techniques only when needed.
- Design for operability: health checks, structured logs, and explicit failure behavior.

### 1.3 Non-Goals (Phase 1)

- Click analytics implementation.
- URL remapping implementation.
- Full container orchestration and CI/CD implementation.
- Production-grade middleware internals (rate limit algorithm implementation deferred).

## 2. API Design

Base URL examples use `https://sho.rt`.

### 2.1 Endpoints

| Method | Path | Purpose | Success |
| --- | --- | --- | --- |
| `POST` | `/api/shorten` | Create short URL | `201 Created` |
| `GET` | `/{short_code}` | Redirect to original URL | `301 Moved Permanently` |
| `GET` | `/health` | Liveness probe | `200 OK` |
| `GET` | `/ready` | Readiness probe (Redis reachable) | `200 OK` |

### 2.2 Request and Response Schemas

#### POST `/api/shorten`

Request JSON:

```json
{
  "url": "https://example.com/articles/redis-sentinel"
}
```

Success (`201`):

```json
{
  "short_code": "0000aZ1",
  "short_url": "https://sho.rt/0000aZ1",
  "original_url": "https://example.com/articles/redis-sentinel"
}
```

Client Errors:

- `400 Bad Request` invalid JSON or unsupported URL scheme.
- `429 Too Many Requests` rate limit exceeded.

Server Errors:

- `500 Internal Server Error` repository or infrastructure failures.

#### GET `/{short_code}`

Success (`301`):

- `Location` header set to original URL.
- Empty body.

Client Errors:

- `404 Not Found` short code does not exist.
- `400 Bad Request` malformed short code.

### 2.3 Error Envelope

JSON errors use a stable envelope:

```json
{
  "error": {
    "code": "invalid_url",
    "message": "url must use http or https"
  }
}
```

Domain errors map to transport-level status codes in handlers; raw internals are never exposed.

## 3. Data Model and Redis Key Design

## 3.1 Domain Model

`ShortenedURL` fields:

- `short_code`: canonical 7-character Base62 code.
- `original_url`: destination URL.
- `created_at`: UTC timestamp.
- `expires_at`: optional TTL/expiration for future use.
- `hits`: optional counter for future analytics mode.

### 3.2 Redis Keys

All keys include a configurable `REDIS_KEY_PREFIX` (default: `urlshortener`).
Examples below use `{prefix}` as the configured prefix placeholder.

| Key | Type | Example | Purpose |
| --- | --- | --- | --- |
| `{prefix}:seq:url_id` | String (integer) | `urlshortener:seq:url_id` | Monotonic ID source (`INCR`). |
| `{prefix}:url:code:{short_code}` | Hash | `urlshortener:url:code:0000aZ1` | Primary mapping and metadata. |
| `{prefix}:id:code:{id}` | String | `urlshortener:id:code:274812` | Reverse lookup/debug support (optional). |
| `{prefix}:pool:codes` | List | `urlshortener:pool:codes` | Pre-generated short-code buffer. |
| `{prefix}:ratelimit:post:{ip}` | Sorted Set | `urlshortener:ratelimit:post:203.0.113.8` | Sliding-window timestamps for POST limiting. |

Primary hash (`{prefix}:url:code:{short_code}`) fields:

- `id`
- `url`
- `created_at`
- `expires_at`
- `hits`

### 3.3 Persistence Configuration

- AOF enabled with `appendfsync everysec`.
- RDB snapshots for point-in-time recovery.
- Sentinel manages automatic master election during failure.

## 4. Short Code Generation (Redis INCR + Base62)

### 4.1 Why this approach

- Guarantees uniqueness without collision retries.
- Constant-time generation path.
- Encoded value is compact and URL-safe.

### 4.2 Alphabet and Capacity

- Alphabet: `0123456789abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ`
- Base: 62
- Fixed minimum length: 7 (left padded with `0`)
- Capacity: `62^7 = 3,521,614,606,208` possible codes

### 4.3 Algorithm

1. Atomically allocate ID with `INCR {prefix}:seq:url_id`.
2. Convert ID to Base62.
3. Left-pad to 7 characters.
4. Persist mapping under `{prefix}:url:code:{short_code}`.

Pseudo-code:

```text
id = INCR(prefix + ":seq:url_id")
code = base62_encode(id)
if len(code) < 7:
  code = left_pad(code, "0", 7)
SET/HSET(prefix + ":url:code:" + code, payload)
return code
```

### 4.4 Decode Usage

Decode is needed for:

- Operational debugging.
- Future sharding route decisions (odd/even parity strategy).

## 5. Component Architecture (Clean Layers)

### 5.1 Layering Rules

- `domain` has no infrastructure dependencies.
- `service` depends on `domain` interfaces, not concrete repositories.
- `repository` implements domain interfaces and owns Redis details.
- `handler` owns HTTP transport concerns only.

### 5.2 Diagram

```mermaid
flowchart TD
    C[Client] --> LB[Load Balancer]
    LB --> H[HTTP Handlers]
    H --> M[Middleware]
    M --> S[Service Layer]
    S --> D[Domain Contracts]
    S --> R[Repository Interface Adapter]
    R --> X[(Redis Master)]
    X --> XR1[(Redis Replica 1)]
    X --> XR2[(Redis Replica 2)]
    S --> E[Base62 Encoder]
```

## 6. Request Flow Diagrams

### 6.1 Shorten Flow (POST)

```mermaid
sequenceDiagram
    autonumber
    participant Client
    participant Handler as URL Handler
    participant RL as Rate Limiter
    participant Service as Shortener Service
    participant Redis as Redis

    Client->>Handler: POST /api/shorten {url}
    Handler->>RL: apply limit (IP window)
    RL-->>Handler: allow
    Handler->>Service: Create(url)

    alt pre-generated code available
      Service->>Redis: LPOP {prefix}:pool:codes
      Redis-->>Service: short_code
    else pool empty
      Service->>Redis: INCR {prefix}:seq:url_id
      Redis-->>Service: id
      Service->>Service: Base62 encode + pad
    end

    Service->>Redis: HSET {prefix}:url:code:{short_code}
    Redis-->>Service: OK
    Service-->>Handler: short_code, short_url, original_url
    Handler-->>Client: 201 Created
```

### 6.2 Redirect Flow (GET)

```mermaid
sequenceDiagram
    autonumber
    participant Client
    participant Handler as URL Handler
    participant Service as Shortener Service
    participant Redis as Redis

    Client->>Handler: GET /{short_code}
    Handler->>Service: Resolve(short_code)
    Service->>Redis: HGETALL {prefix}:url:code:{short_code}
    Redis-->>Service: metadata

    alt found
      Service-->>Handler: original_url
      Handler-->>Client: 301 Location: original_url
    else missing
      Service-->>Handler: not_found
      Handler-->>Client: 404 Not Found
    end
```

### 6.3 Data Flow (Write and Read)

```mermaid
flowchart LR
    A[POST /api/shorten] --> B[Validate URL]
    B --> C[Generate or Pop Code]
    C --> D[Persist Mapping in Redis]
    D --> E[Return short_url + original_url]
    F[GET /code] --> G[Lookup Mapping]
    G --> H{Found?}
    H -->|Yes| I[301 Redirect]
    H -->|No| J[404 Response]
```

## 7. Fault Tolerance Architecture

### 7.1 Topology

```text
Internet
   |
   v
+----------------+
|   Virtual IP   |  <- Keepalived or cloud LB endpoint
+-------+--------+
        |
   +----+----+
   |         |
   v         v
+-----+   +-----+
| LB A|   | LB S|  <- Active / Standby
+--+--+   +-----+
   |
   +---------+---------+
   |         |         |
   v         v         v
+-----+   +-----+   +-----+
|App 1|   |App 2|   |App 3|  <- Stateless instances
+--+--+   +--+--+   +--+--+
   |         |         |
   +---------+----+----+
                 |
                 v
         +---------------+
         | Sentinel x3   |
         +-------+-------+
                 |
                 v
             +-------+
             |Master |
             +---+---+
                 |
         +-------+-------+
         |               |
         v               v
      +------+        +------+
      |Repl 1|        |Repl 2|
      +------+        +------+
```

### 7.2 Failure Behavior

- App node loss: traffic continues via remaining stateless instances.
- LB active loss: VIP fails over to standby.
- Redis master loss: Sentinel promotes a replica and clients reconnect via Sentinel discovery.
- Replica loss: master remains available; redundancy is reduced until recovery.

## 8. Scalability Strategy

### 8.1 Baseline Scaling

- Horizontally scale app instances behind LB.
- Keep redirect path read-optimized with single Redis key lookup.

### 8.2 Pre-Generation Pool

- Background worker keeps `{prefix}:pool:codes` above threshold.
- Write path uses `LPOP` before fallback to `INCR + Base62`.
- Suggested defaults:
  - target size: 10,000
  - refill threshold: 3,000

### 8.3 Sharding Plan (Deferred Activation)

For extreme write throughput:

- Shard A: odd IDs (`INCRBY 2` starting at 1)
- Shard B: even IDs (`INCRBY 2` starting at 2)
- Decode short code to ID, then route by parity.
- Begin with one shard; activate parity routing only when required by measured load.
- When sharding is activated, configuration must expand from a single `REDIS_ADDR` to
  multi-endpoint shard routing metadata (for example, shard-to-endpoint mapping and
  per-shard Sentinel master names).

## 9. Security Considerations

- Validate URL syntax and restrict scheme to `http` and `https`.
- Block localhost, loopback, and private network ranges to reduce SSRF risk.
- Enforce POST rate limiting per source IP.
- Keep redirect endpoint lightweight to reduce attack amplification.
- Sanitize logs to avoid leaking secrets in URLs.
- Keep Redis access private to internal network; protect with auth/TLS where available.

## 10. Observability

### 10.1 Logging

- Use `slog` structured logs.
- Recommended fields: `request_id`, `method`, `path`, `status`, `duration_ms`, `client_ip`, `error_code`.

### 10.2 Metrics (Future-Ready)

- `url_shortener_requests_total` (counter, by route/status)
- `url_shortener_request_duration_seconds` (histogram)
- `url_shortener_redirect_total` (counter)
- `url_shortener_redis_operations_total` (counter, by command/result)
- `url_shortener_active_connections` (gauge)
- `url_shortener_pool_depth` (gauge)

### 10.3 Health Probes

- `/health`: process liveness, no external dependency check.
- `/ready`: Redis connectivity check for traffic readiness.

## 11. Deployment Architecture

```mermaid
flowchart TB
    subgraph Edge
      DNS[DNS] --> VIP[VIP / Public LB]
    end

    subgraph AppCluster
      VIP --> APP1[App Pod 1]
      VIP --> APP2[App Pod 2]
      VIP --> APPN[App Pod N]
    end

    subgraph Data
      APP1 --> RSM[(Redis Sentinel Endpoint)]
      APP2 --> RSM
      APPN --> RSM
      RSM --> RM[(Redis Master)]
      RM --> RR1[(Replica 1)]
      RM --> RR2[(Replica 2)]
    end
```

Operational notes:

- Use rolling deployments for app instances.
- Keep config externalized via environment variables.
- Ensure graceful shutdown timeout is aligned with ingress drain timeout.

## 12. Future Considerations

- **302 tracking mode**: optional redirect tracking without browser/permanent cache behavior.
- **URL remapping**: controlled update API with audit trail and cache invalidation strategy.
- **Analytics pipeline**: event stream for click metrics and geolocation enrichment.
- **Abuse detection**: reputation scoring and domain blocklist service integration.
- **Custom aliases**: user-selected vanity code with uniqueness and moderation rules.

## 13. Implementation Boundary for This Phase

This phase provides:

- architecture and operating model,
- compile-safe code scaffolding,
- interface-first package layout.

This phase does not provide full runtime behavior or complete middleware/storage logic.
