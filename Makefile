.PHONY: run build air db-up db-down db-reset migrate

run:
	@echo "Starting server..."
	go run cmd/server/main.go

build:
	@echo "Building binary..."
	go build -o bin/server cmd/server/main.go

air:
	@echo "Starting with hot reload..."
	air

db-up:
	@echo "Starting PostgreSQL..."
	docker compose up -d
	@echo "Waiting for PostgreSQL to be ready..."
	@sleep 3
	@echo "PostgreSQL is ready!"

db-down:
	@echo "Stopping PostgreSQL..."
	docker compose down

db-reset:
	@echo "Resetting database..."
	docker compose down -v
	docker compose up -d
	@sleep 3
	@echo "Database reset complete!"

migrate:
	@echo "Running migrations..."
	go run cmd/migrate/main.go
