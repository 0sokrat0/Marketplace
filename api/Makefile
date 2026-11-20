include .env.example
export

.PHONY: help up down logs run test integration-test linter-golangci format mock deps clean

help: ## Display this help screen
	@awk 'BEGIN {FS = ":.*##"; printf "Usage:\n  make <target>\n"} /^[a-zA-Z0-9_-]+:.*?##/ { printf "  %-22s %s\n", $$1, $$2 } /^##@/ { printf "\n%s\n", substr($$0, 5) }' $(MAKEFILE_LIST)

up: ## Build the image and start the API on http://localhost:5081
	docker compose up --build -d

down: ## Stop the container
	docker compose down

logs: ## Follow the API log
	docker compose logs -f api

run: ## Run the API without Docker
	go run ./cmd/app

test: ## Unit tests with mocks
	go test -race -covermode atomic ./internal/... ./pkg/...

integration-test: ## End-to-end scenarios on a temporary SQLite database
	go test ./integration-test/...

linter-golangci: ## Lint with the config of go-clean-template
	golangci-lint run

format: ## Format code
	golangci-lint fmt

mock: ## Regenerate mocks, needs mockgen in PATH
	mockgen -source=internal/usecase/contracts.go -destination=internal/usecase/mocks_usecase_test.go -package=usecase_test
	mockgen -source=internal/repo/contracts.go -destination=internal/usecase/mocks_repo_test.go -package=usecase_test

deps: ## Tidy modules
	go mod tidy && go mod verify

clean: ## Stop the container and erase the database
	docker compose down -v
