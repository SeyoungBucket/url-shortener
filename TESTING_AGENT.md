# TESTING_AGENT

This file tracks test and lint scope for agent-driven updates.

## Module Test Scope

| Module | Scope | Command |
| --- | --- | --- |
| `internal/service` | Base62 and service behaviors | `go test ./internal/service/...` |
| `internal/repository` | Redis repository integration and contract tests | `go test ./internal/repository/...` |
| `internal/handler` | HTTP handlers and router behavior | `go test ./internal/handler/...` |
| `cmd/server` | Application bootstrap checks | `go test ./cmd/server/...` |

## Module Lint Scope

| Module | Scope | Command |
| --- | --- | --- |
| `./...` | Full static analysis baseline | `go vet ./...` |

## Test Type Requirements

- Unit tests for pure logic (`internal/service`).
- Integration tests for Redis behavior (`internal/repository`) using disposable Redis.
- HTTP handler tests for request/response contracts (`internal/handler`).
- End-to-end smoke tests can be added after runtime behavior is implemented.
