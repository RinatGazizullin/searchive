# Searchive

Облачное файловое хранилище с автоматической индексацией содержимого, полнотекстовым и метаданным поиском, версионированием файлов и ролевым управлением доступом.

## Возможности

- **Проекты и файловое дерево**. Организация файлов по проектам и вложенным папкам, версионирование, корзина с отложенным удалением и квоты хранилища на пользователя.
- **Асинхронная индексация содержимого**. Выделенный воркер извлекает текст из документов, распознаёт текст на изображениях, считывает метаданные и генерирует теги.
- **Умный поиск**. Полнотекстовый поиск с переключением строгого и нестрогого режимов, а также фильтрацией по проектам, тегам, типам, размеру и метаданным.
- **Совместная работа**. Разграничение прав на уровне проектов и отдельных узлов, приглашения, запросы доступа, блокировка файлов, комментарии с упоминаниями и лента активности.
- **Администрирование и безопасность**. Управление сессиями, аудит входов, модерация контента и настройка квот пользователей.

## Технологический стек

- **Backend**. Go 1.26, Chi, pgx v5, sqlc, Goose, gRPC / Protobuf, MinIO Go SDK
- **Воркер**. Go-супервизор + C++20-процессор, CMake, Poppler, Tesseract OCR, Exiv2, libzip, pugixml, ONNX Runtime
- **Frontend**. React 19, TypeScript, Vite, Material UI 7, TanStack Query, Zustand, React Hook Form + Zod
- **Хранение данных**. PostgreSQL 18, SeaweedFS

## Быстрый старт

### Требования

- Go 1.26+
- Node.js 20+ и npm
- Docker и Docker Compose
- CMake и компилятор C++20

### 1. Запуск инфраструктуры и миграций

```bash
make dev-infra
```

Поднимает PostgreSQL 18 (`localhost:5432`) и SeaweedFS (`localhost:9000`), создаёт бакет (`searchive`) и применяет миграции.

### 2. Настройка переменных окружения

```bash
cp backend/.env.example backend/.env
cp worker/.env.example worker/.env
```

### 3. Запуск бэкенда

```bash
make dev-backend
```

API доступен на `http://127.0.0.1:18081`, gRPC-сервер для воркеров на `127.0.0.1:9090`.

### 4. Запуск воркера индексации

Через Docker.

```bash
docker build -f worker/Dockerfile -t searchive-worker:local .
docker run --rm --network host \
  -e WORKER_GRPC_ADDR=127.0.0.1:9090 \
  -e WORKER_GRPC_TOKEN=dev-worker-token \
  -e WORKER_GRPC_INSECURE=true \
  -e OCR_LANGUAGES=rus+eng \
  searchive-worker:local
```

Либо локально.

```bash
make build-processor
make dev-worker
```

### 5. Запуск фронтенда

```bash
cd frontend && npm install
make dev-frontend
```

Веб-интерфейс откроется на `http://localhost:5173`.

## Полезные команды

```bash
make test          # Тесты бэкенда и воркера
make lint          # Проверки go vet, golangci-lint и sqlc
make sqlc          # Генерация и валидация sqlc-запросов
make proto         # Генерация gRPC-кода из proto
make migrate-up    # Применить миграции БД
make migrate-down  # Откатить последнюю миграцию
make db-down       # Остановить локальные Docker-сервисы
```

## Структура репозитория

```text
api/            OpenAPI спецификация REST API
backend/        Go HTTP-gRPC-сервер (domain, service, postgres, storage, transport)
deploy/         Скрипты деплоя
docs/           План архитектуры, SRS, бенчмарки и прототипы интерфейса
frontend/       React, TypeScript SPA
gen/go/         Сгенерированный Protobuf/gRPC Go-код
migrations/     SQL-миграции Goose
proto/          gRPC-контракт воркера
sql/            Схема БД и запросы sqlc
worker/         Go gRPC-раннер, C++20-процессор файлов и Dockerfile
```
