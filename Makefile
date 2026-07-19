.PHONY: all build run require-env sqlc sqlc-vet db-up db-down db-reset \
        goose-up goose-down goose-status goose-create mocks lint test tidy

COMPOSE := docker compose -f docker/docker-compose.dev.yaml
GOOSE   := $(COMPOSE) run --rm --entrypoint goose identity_goose -dir=/migrations

# Local settings live in .env, which is untracked. Create it from .env.example.
# Values already present in the environment win over the file.
-include .env
export

# Full local gate: lint, tests, binary.
all: lint test build

# Build the service binary into bin/.
build:
	go build -o bin/service ./cmd/service

# Run the service from source against the local stack.
run: require-env
	go run ./cmd/service

# Fail with an instruction rather than a wall of missing-variable errors.
require-env:
	@test -f .env || { \
		echo "no .env found; copy the example and fill it in:"; \
		echo "  cp .env.example .env"; \
		exit 1; \
	}

# Generate type-safe database access code from SQL queries.
sqlc:
	sqlc generate

# Enforce query rules (no physical row removal).
sqlc-vet:
	sqlc vet

# Start the local database and apply migrations.
db-up:
	$(COMPOSE) up -d

# Stop the local database, keeping its data.
db-down:
	$(COMPOSE) down

# Wipe the local database and rebuild it from scratch.
db-reset:
	$(COMPOSE) down -v
	$(COMPOSE) up -d

# Apply pending database migrations.
goose-up:
	$(GOOSE) up

# Roll back the most recent database migration.
goose-down:
	$(GOOSE) down

# Show which migrations have been applied.
goose-status:
	$(GOOSE) status

# Scaffold a new migration (usage: make goose-create NAME=add_something).
goose-create:
	$(GOOSE) create $(NAME) sql

# Regenerate interface mocks.
mocks:
	go generate ./...

# Run linters.
lint:
	golangci-lint run ./...

# Run tests with the race detector.
test:
	go test -race ./...

# Sync module dependencies.
tidy:
	go mod tidy
