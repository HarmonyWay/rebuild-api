-include .env
export

API_DIR := rebuild-api
MIGRATIONS := $(API_DIR)/migrations

.PHONY: up down logs psql run build test lint migrate-up migrate-down migrate-new

up:            ## start postgres + minio
	docker compose up -d
down:          ## stop infrastructure
	docker compose down
logs:
	docker compose logs -f
psql:          ## open psql shell in the container
	docker compose exec postgres psql -U $(POSTGRES_USER) -d $(POSTGRES_DB)

run:
	cd $(API_DIR) && go run ./cmd/api-server
build:
	cd $(API_DIR) && go build -o ../bin/api-server ./cmd/api-server
test:
	cd $(API_DIR) && go vet ./... && go test ./...
lint:
	cd $(API_DIR) && golangci-lint run ./...

migrate-up:
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" up
migrate-down:
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" down 1
migrate-new:   ## make migrate-new name=create_users
	migrate create -ext sql -dir $(MIGRATIONS) -seq $(name)
