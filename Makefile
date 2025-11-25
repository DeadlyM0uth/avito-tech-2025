.PHONY: build run test clean docker-up docker-down migrate

# Переменные
BINARY_NAME=main
DOCKER_COMPOSE=docker-compose

# Сборка приложения
build:
	go build -o $(BINARY_NAME) ./cmd/server

# Запуск приложения локально
run:
	go run ./cmd/server

# Запуск тестов
test:
	go test -v ./...

# Очистка
clean:
	go clean
	rm -f $(BINARY_NAME)

# Запуск через docker-compose
docker-up:
	$(DOCKER_COMPOSE) up --build

# Остановка docker-compose
docker-down:
	$(DOCKER_COMPOSE) down

# Применение миграций (локально)
migrate:
	@echo "Миграции применяются автоматически при docker-compose up"

# Форматирование кода
fmt:
	go fmt ./...

# Линтинг
lint:
	golangci-lint run

