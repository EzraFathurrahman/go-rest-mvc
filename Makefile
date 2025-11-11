.PHONY: help run build test clean dev install migrate db-up db-down

help: ## Show this help message
	@echo 'Usage: make [target]'
	@echo ''
	@echo 'Available targets:'
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

install: ## Install dependencies
	go mod download
	go mod tidy

run: ## Run the application
	go run main.go

dev: ## Run with hot reload (requires air)
	air

build: ## Build the application
	go build -o bin/app main.go

test: ## Run tests
	go test -v ./...

test-coverage: ## Run tests with coverage
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out

clean: ## Clean build files
	rm -rf bin/
	rm -f coverage.out

db-up: ## Start PostgreSQL with Docker
	docker-compose up -d postgres

db-down: ## Stop PostgreSQL
	docker-compose down

db-reset: ## Reset database (drop and recreate)
	docker-compose down -v
	docker-compose up -d postgres
	sleep 3
	make run

docker-build: ## Build docker image
	docker build -t golang-fiber-clean .

docker-run: ## Run docker container
	docker-compose up

docker-down: ## Stop docker containers
	docker-compose down

setup: ## Initial setup (copy .env and install deps)
	cp .env.example .env
	make install
	@echo "✅ Setup complete!"
	@echo "📝 Edit .env file with your database configuration"
	@echo "🚀 Run 'make db-up' to start PostgreSQL"
	@echo "🚀 Run 'make run' to start the application"
