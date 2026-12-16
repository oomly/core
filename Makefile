.PHONY: build run test lint clean generate

SQLC ?= go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BRANCH ?= $(shell git rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)
VERSION_FLAGS = -X grow-together/internal/version.Commit=$(COMMIT) -X grow-together/internal/version.Branch=$(BRANCH)

build:
	go build -ldflags "$(VERSION_FLAGS)" -o .build/api ./cmd/api

run:
	go run -ldflags "$(VERSION_FLAGS)" ./cmd/api

test:
	go test ./...

lint:
	golangci-lint run ./...

generate:
	$(SQLC) generate

clean:
	rm -rf .build/
