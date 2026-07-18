.PHONY: all build run sqlc sqlc-vet goose-up goose-down lint test tidy

# Full local gate: query rules, lint, tests, binary.
all: sqlc-vet lint test build

# Build the service binary into bin/.
build:
	go build -o bin/service ./cmd/service

# Run the service from source.
run:
	go run ./cmd/service

# Generate type-safe database access code from SQL queries.
sqlc:
	sqlc generate

# Enforce query rules (no physical row removal).
sqlc-vet:
	sqlc vet

# Apply pending database migrations.
goose-up:
	goose -dir migrations postgres "$(DATABASE_DSN)" up

# Roll back the most recent database migration.
goose-down:
	goose -dir migrations postgres "$(DATABASE_DSN)" down

# Run linters.
lint:
	golangci-lint run ./...

# Run tests with the race detector.
test:
	go test -race ./...

# Sync module dependencies.
tidy:
	go mod tidy
