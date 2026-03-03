# Phase 1 placeholder.
# Production image hardening and runtime tuning are part of Phase 2.
FROM golang:1.22-alpine

WORKDIR /app
COPY . .

RUN go build ./...

CMD ["go", "run", "./cmd/server"]
