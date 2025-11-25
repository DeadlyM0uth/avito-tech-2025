# PR Reviewer Service

Сервис для автоматического назначения ревьюеров на Pull Request'ы.

## Описание

Микросервис, который автоматически назначает ревьюеров на Pull Request'ы из команды автора, позволяет выполнять переназначение ревьюверов и получать список PR'ов, назначенных конкретному пользователю, а также управлять командами и активностью пользователей.

## Технологии

- **Go 1.25** - язык программирования
- **PostgreSQL 15** - база данных
- **chi** - HTTP роутер
- **pgx/v5** - драйвер PostgreSQL
- **Docker & Docker Compose** - контейнеризация

## Структура проекта

```
.
├── cmd/
│   └── server/
│       └── main.go          # Точка входа приложения
├── internal/
│   ├── run/                 # Запуск сервера
│   ├── config/              # Работа с конфигами
│   ├── logger/              # Логгер сервера
│   ├── database/            # Настройка подключения к БД
│   ├── handler/             # HTTP handlers
│   ├── models/              # Модели данных
│   ├── repository/          # Репозитории для работы с БД
│   └── service/            # Бизнес-логика
├── migrations/             # SQL миграции
├── docker-compose.yml      # Конфигурация Docker Compose
├── Dockerfile              # Образ приложения
├── Makefile               # Команды для сборки и запуска
└── README.md              # Документация
```

## Быстрый старт

### Запуск через Docker Compose

```bash
docker-compose up --build
```

Сервис будет доступен на порту `8080`. Миграции применяются автоматически при первом запуске.

### Локальный запуск

1. Установите зависимости:
```bash
go mod download
```

2. Запустите PostgreSQL (через Docker):
```bash
docker-compose up postgres -d
```

3. Запустите приложение:
```bash
make run
# или
go run ./cmd/server
```

## API Endpoints

API соответствует OpenAPI спецификации из файла `openapi.yml`.

### Teams (Команды)

- `POST /team/add` - Создать команду с участниками (создаёт/обновляет пользователей)
- `GET /team/get?team_name=...` - Получить команду с участниками по имени

### Users (Пользователи)

- `POST /users/setIsActive` - Установить флаг активности пользователя
- `GET /users/getReview?user_id=...` - Получить список PR'ов, назначенных пользователю на ревью

### Pull Requests

- `POST /pullRequest/create` - Создать PR и автоматически назначить до 2 ревьюверов из команды автора
- `POST /pullRequest/merge` - Пометить PR как MERGED (идемпотентная операция)
- `POST /pullRequest/reassign` - Переназначить конкретного ревьювера на другого из его команды

### Health Check

- `GET /health` - Проверка состояния сервиса

## Примеры использования

### Создание команды с участниками

```bash
curl -X POST http://localhost:8080/team/add \
  -H "Content-Type: application/json" \
  -d '{
    "team_name": "payments",
    "members": [
      {
        "user_id": "u1",
        "username": "Alice",
        "is_active": true
      },
      {
        "user_id": "u2",
        "username": "Bob",
        "is_active": true
      }
    ]
  }'
```

### Получение команды

```bash
curl "http://localhost:8080/team/get?team_name=payments"
```

### Установка активности пользователя

```bash
curl -X POST http://localhost:8080/users/setIsActive \
  -H "Content-Type: application/json" \
  -d '{
    "user_id": "u2",
    "is_active": false
  }'
```

### Создание PR

```bash
curl -X POST http://localhost:8080/pullRequest/create \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001",
    "pull_request_name": "Add search",
    "author_id": "u1"
  }'
```

При создании PR автоматически назначаются до 2 активных ревьюеров из команды автора (исключая самого автора).

### Переназначение ревьюера

```bash
curl -X POST http://localhost:8080/pullRequest/reassign \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001",
    "old_user_id": "u2"
  }'
```

### Merge PR

```bash
curl -X POST http://localhost:8080/pullRequest/merge \
  -H "Content-Type: application/json" \
  -d '{
    "pull_request_id": "pr-1001"
  }'
```

### Получение PR'ов пользователя

```bash
curl "http://localhost:8080/users/getReview?user_id=u2"
```

## Бизнес-логика

1. **Автоматическое назначение ревьюеров**: При создании PR автоматически назначаются до 2 активных ревьюеров из команды автора, исключая самого автора.

2. **Переназначение ревьюера**: Заменяет одного ревьюера на случайного активного участника из команды заменяемого ревьювера.

3. **Защита от изменений**: После перевода PR в статус `MERGED` изменение состава ревьюверов запрещено.

4. **Идемпотентность merge**: Повторный вызов merge не приводит к ошибке и возвращает актуальное состояние PR.

5. **Активность пользователей**: Пользователи с `isActive = false` не назначаются на ревью.

## Переменные окружения

- `DB_HOST` - хост базы данных (по умолчанию: `localhost`)
- `DB_PORT` - порт базы данных (по умолчанию: `5432`)
- `DB_USER` - пользователь БД (по умолчанию: `prreviewer`)
- `DB_PASSWORD` - пароль БД (по умолчанию: `prreviewer`)
- `DB_NAME` - имя БД (по умолчанию: `prreviewer`)
- `DB_SSLMODE` - режим SSL (по умолчанию: `disable`)
- `PORT` - порт приложения (по умолчанию: `8080`)

## Makefile команды

- `make build` - Собрать приложение
- `make run` - Запустить приложение локально
- `make test` - Запустить тесты
- `make docker-up` - Запустить через docker-compose
- `make docker-down` - Остановить docker-compose
- `make fmt` - Форматировать код
- `make clean` - Очистить артефакты сборки

## Принятые решения

1. **Структура проекта**: Использована стандартная структура Go-проекта с разделением на слои (handler, service, repository).

2. **База данных**: PostgreSQL с использованием pgx/v5 для эффективной работы с пулом соединений.

3. **Роутинг**: chi для легковесного и быстрого роутинга.

4. **Миграции**: SQL миграции применяются автоматически при запуске PostgreSQL через docker-entrypoint-initdb.d.

5. **Обработка ошибок**: Централизованная обработка ошибок через HTTP handlers с соответствующими статус-кодами.

6. **Транзакции**: Использование транзакций для атомарности операций создания PR с назначением ревьюеров.

7. **Случайный выбор ревьюеров**: Использование `rand.Shuffle` для случайного выбора ревьюеров из доступных кандидатов.

## Производительность

- Объём данных: до 20 команд и до 200 пользователей
- RPS: 5
- SLI времени ответа: 300 мс
- SLI успешности: 99.9%

## Лицензия

Это тестовое задание для стажёра Backend (осенняя волна 2025).

