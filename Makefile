-include .env
export

API_DIR := rebuild-api
MIGRATIONS := $(API_DIR)/migrations

.PHONY: up down logs psql run build test test-db test-integration lint migrate-up migrate-down migrate-new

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
test-db:       ## create the rebuild_test database if it is missing
	docker compose exec -T postgres psql -U $(POSTGRES_USER) -d postgres -tAc \
		"SELECT 1 FROM pg_database WHERE datname = 'rebuild_test'" | grep -q 1 || \
		docker compose exec -T postgres createdb -U $(POSTGRES_USER) rebuild_test
# The database name must end in _test: the tests drop all tables there.
INTEGRATION_DB_URL := postgres://$(POSTGRES_USER):$(POSTGRES_PASSWORD)@localhost:$(POSTGRES_PORT)/rebuild_test?sslmode=disable
test-integration: test-db  ## tests against the real Postgres (needs `make up`)
	cd $(API_DIR) && TEST_DATABASE_URL='$(INTEGRATION_DB_URL)' go test -count=1 ./...
lint:
	cd $(API_DIR) && golangci-lint run ./...

# The server applies migrations itself on start; these are for manual work.
migrate-up:
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" up
migrate-down:
	migrate -path $(MIGRATIONS) -database "$(DATABASE_URL)" down 1
migrate-new:   ## make migrate-new name=create_users
	migrate create -ext sql -dir $(MIGRATIONS) -seq $(name)
