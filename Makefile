-include .env
export $(shell sed 's/=.*//' .env)

GOOSE_DRIVER = postgres
MIGRATIONS_DIR = migrations
DB_DSN := "host=$(POSTGRES_HOST) port=$(POSTGRES_PORT) dbname=$(POSTGRES_DB) user=$(POSTGRES_USER) password=$(POSTGRES_PASSWORD) sslmode=disable"

TARGET ?= couriersvc # CHANGE THIS TO BINARY NAME LATER

.PHONY: help
help:
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@awk 'BEGIN {FS = ":.*?## "} /^[a-zA-Z_-]+:.*?## / {printf "  %-20s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

.PHONY: db-up
db-up:
	docker-compose up -d

.PHONY: db-down
db-down:
	docker-compose down -v

.PHONY: migrate-up
migrate-up:
	@echo "Applying migrations from $(MIGRATIONS_DIR)..."
	@goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) $(DB_DSN) up

.PHONY: migrate-down
migrate-down:
	@echo "Rolling back last migration..."
	@goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) $(DB_DSN) down

.PHONY: migrate-status
migrate-status:
	@echo "Migration status in $(MIGRATIONS_DIR):"
	@goose -dir $(MIGRATIONS_DIR) $(GOOSE_DRIVER) $(DB_DSN) status

.PHONY: migrate-create
migrate-create:
	@if [ -z "$(NAME)" ]; then \
		echo "Error: NAME is required. Usage: make migrate-create NAME=your_migration_name"; \
		exit 1; \
	fi
	@goose -dir $(MIGRATIONS_DIR) create $(NAME) sql

.PHONY: migrate-reset
migrate-reset:
	@echo "Resetting database..."
	@goose -dir $(MIGRATIONS_DIR) postgres $(DB_DSN) reset
	@echo "Reapplying migrations in $(MIGRATIONS_DIR)..."
	@goose -dir $(MIGRATIONS_DIR) postgres $(DB_DSN) up

mocks:
	@echo "Generating mocks..."

	@mockgen -destination=internal/services/courier/mocks/mock_courier_repo.go -package=mocks ./internal/services/courier courierRepository
	@mockgen -destination=internal/services/delivery/mocks/mock_courier_repo.go -package=mocks ./internal/services/delivery courierRepository
	@mockgen -destination=internal/services/delivery/mocks/mock_delivery_repo.go -package=mocks ./internal/services/delivery deliveryRepository
	@mockgen -destination=internal/services/background/mocks/mock_courier_releaser.go -package=mocks ./internal/services/background courierReleaser
	@mockgen -destination=internal/services/background/mocks/mock_delivery_assigner.go -package=mocks ./internal/services/background deliveryAssigner
	@mockgen -destination=internal/services/background/mocks/mock_order_gateway.go -package=mocks ./internal/services/background orderGateway
	@mockgen -destination=internal/infrastructure/transport/http/handlers/courier/mocks/mock_courier_service.go -package=mocks ./internal/infrastructure/transport/http/handlers/courier courierService
	@mockgen -destination=internal/infrastructure/transport/http/handlers/delivery/mocks/mock_delivery_service.go -package=mocks ./internal/infrastructure/transport/http/handlers/delivery deliveryService

	@echo "Mocks generated successfully"


.PHONY: build
build:
	@echo "Выполняется go build для таргета ${TARGET}"
	@mkdir -p .bin
	@go build -o ./bin/${TARGET} ./cmd/${TARGET}

.PHONY: run
run:
	go run cmd/couriersvc/main.go

COVERAGE_FILE ?= coverage.out

## test: run all tests
.PHONY: test
test:
	@go test --race -count=1 -coverprofile='$(COVERAGE_FILE)' ./...
	@go tool cover -func='$(COVERAGE_FILE)' | grep ^total | tr -s '\t'

.PHONY: coverage
coverage:
	@go test ./... -coverprofile cover.out.tmp && \
    cat cover.out.tmp \
    	| grep -v "main.go" \
    	| grep -v "mocks/" \
    	| grep -v "pkg/" \
    	| grep -v "repository/" \
    	| grep -v "app.go" \
    	> cover.out && \
    rm cover.out.tmp && \
    go tool cover -func cover.out

dev: db-up migrate-up run
