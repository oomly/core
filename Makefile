.PHONY: build run test test-integration lint ok clean generate generate-mocks

SQLC ?= go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.29.0
GOLANGCI_LINT ?= go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.12.2
COMMIT ?= $(shell git rev-parse --short HEAD 2>/dev/null || echo unknown)
BRANCH ?= $(shell git rev-parse --abbrev-ref HEAD 2>/dev/null || echo unknown)
VERSION_FLAGS = -X oomly/internal/version.Commit=$(COMMIT) -X oomly/internal/version.Branch=$(BRANCH)

build:
	go build -ldflags "$(VERSION_FLAGS)" -o .build/api ./cmd/api

run:
	go run -ldflags "$(VERSION_FLAGS)" ./cmd/api

test: generate-mocks
	go test -race -cover ./...

test-integration:
	@test -n "$$TEST_DATABASE_URL" || { echo "TEST_DATABASE_URL is required"; exit 1; }
	go test -race -tags=integration -count=1 -timeout=2m \
		-coverpkg=./internal/db/...,./internal/transport/http/...,./internal/usecase/users ./tests/...

lint: generate-mocks
	$(GOLANGCI_LINT) run --build-tags integration ./...

ok:
	$(MAKE) build
	$(MAKE) lint
	$(MAKE) test

generate: generate-mocks
	$(SQLC) generate

generate-mocks:
	go generate -run mockgen ./...

clean:
	rm -rf .build/
