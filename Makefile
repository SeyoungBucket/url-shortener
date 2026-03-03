SHELL := /bin/bash

.PHONY: build test lint run docker-up docker-down clean

build:
	go build ./...

test:
	go test ./...

lint:
	go vet ./...

run:
	go run ./cmd/server

docker-up:
	docker compose up -d

docker-down:
	docker compose down

clean:
	rm -rf bin dist coverage *.out
