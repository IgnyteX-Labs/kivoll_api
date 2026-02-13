.PHONY: help up-test-db down-test-db test run docker-package db-up db-down db-rebuild db-reset test-postgres api-docs

# Database variables
DB_IMAGE = ghcr.io/ignytex-labs/kivoll_db:0.1.0
DEV_CONTAINER = kivoll_dev_db
DEV_VOLUME = pgdata
DEV_PORT = 5432

help: ## Show this help.
	@grep -E '^[a-zA-Z0-9._%-]+:.*?## ' $(MAKEFILE_LIST) | sort | awk 'BEGIN{FS=":.*?## "}{printf "\033[36m%-25s\033[0m %s\n", $$1, $$2}'

fmt:
	go fmt ./...

lint:
	golangci-lint run

test:
	go test ./...

run:
	go run ./cmd/api

build:
	go build -o bin/api ./cmd/api

SWAG ?= $(shell go env GOPATH)/bin/swag

api-docs: ## Generate Swagger docs
	$(SWAG) init -g cmd/kivoll_api/main.go -o docs/swagger --parseDependency --parseInternal

# Run section
# (placeholders — implement how to run the app locally)
run: ## Run the application locally
	@echo "TODO: implement run target"

# Docker packaging / container targets
# (placeholders — implement packaging or image build/push targets)
docker-package: ## Build and package the application into a container (TODO)
	@echo "TODO: implement docker-package target"

# Database management targets
check-env:
	@if [ ! -f .env ]; then \
		echo "! Error: .env file not found!"; \
		echo "! Please copy .env.example to .env and update it with your settings."; \
		exit 1; \
	fi

env: check-env  ## Set up environment variables in your shell
	@echo "To load environment variables, run:"
	@echo "  set -a; . ./.env; set +a"

db-up: check-env ## Start the development database
	@echo "Starting development database..."
	docker run -d --name $(DEV_CONTAINER) --env-file .env --volume $(DEV_VOLUME):/var/lib/postgresql --restart unless-stopped --publish $(DEV_PORT):5432 $(DB_IMAGE) postgres -c log_statement=all
	@echo "✓ Database is starting. Waiting for health check..."
	@docker ps --filter name=$(DEV_CONTAINER)

db-down: ## Stop the development database
	@echo "Stopping development database..."
	docker stop $(DEV_CONTAINER) || true
	docker rm $(DEV_CONTAINER) || true
	@echo "✓ Database stopped"

db-reset:  ## Reset the development database volume (data will be lost)
	$(MAKE) db-down
	docker volume rm $(DEV_VOLUME) || true
	@echo "✓ Database data removed"
