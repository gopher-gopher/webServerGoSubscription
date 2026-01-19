DOCKER_COMPOSE := docker-compose

.PHONY: build up down logs run run-dev swagger

run:
	@echo "🛠 Building Go binary..."
	$(DOCKER_COMPOSE) up -d --build

run-dev:
	@echo "🛠 Building Go binary..."
	$(DOCKER_COMPOSE) up --build

build:
	@echo "🛠 Building Go binary..."
	$(DOCKER_COMPOSE) build -t $(APP_NAME) .

up:
	@echo "🚀 Starting containers..."
	$(DOCKER_COMPOSE) up -d

down:
	@echo "🛑 Stopping containers..."
	$(DOCKER_COMPOSE) down

logs:
	$(DOCKER_COMPOSE) logs -f

swagger:
	@echo "📚 Generating Swagger documentation..."
	@swag init -g cmd/main.go -o docs
	@echo "✅ Swagger documentation generated in docs/"
