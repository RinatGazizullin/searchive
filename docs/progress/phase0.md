# Progress: phase0

- **Status:** `done`
- **Branch:** `feature/phase0` → merged into `develop` (Git Flow `--no-ff`)
- **Last commit:** `feat(shared): scaffold backend foundation, TxManager, and Postgres error mapping`
- **Updated at:** `2026-12-21 17:07`

## Чек-лист
- [x] 0.1. Миграции `goose` (`migrations/00001_init.sql`, `migrations/embed.go`, `migrations/go.mod`) и проверка `sqlc` (`91064d3`)
- [x] 0.2. gRPC-контракт (`proto/worker/v1/worker.proto`) и Go-биндинги (`gen/go/worker/v1/`, `gen/go/go.mod`) (`e4737d2`)
- [x] 0.3. REST API контракт (`api/openapi.yaml` — 72 пути, 85 операций, 62 схемы) (`898014b`)
- [x] 0.4. Shared Kernel (`backend/internal/domain/shared/`), `backend/internal/application/tx.go`, `backend/internal/infrastructure/postgres/{pool,tx,errors}.go`, `backend/internal/infrastructure/config/config.go`, `backend/internal/transport/http/{response,errors}.go`, `backend/web/embed.go`, `backend/cmd/server/main.go`, `backend/go.mod` + `go.sum` (предзагружены зависимости Phase 1: `pgx/v5`, `chi/v5`, `goose/v3`, `grpc`, `protobuf`, `bcrypt`, `minio-go/v7`)

## Текущий шаг (чтобы следующий запуск продолжил без потерь)
- Phase 0 полностью завершён и влит в `develop`.
- Следующий шаг: параллельный запуск агентов Phase 1 (`agent1-identity-workspace`, `agent2-storage-core`, `agent3-indexing-search`, `agent4-collab-mod-activity`, `agent5-worker-cpp`, `agent6-devops-ci`) от ветки `develop`.

## Принятые решения и важные детали
- `migrations/embed.go` (`github.com/RinatGazizullin/searchive/migrations`) экспортирует `FS embed.FS` для встраивания `migrations/*.sql` без дублирования.
- `gen/go/go.mod` (`github.com/RinatGazizullin/searchive/gen/go`) переиспользуется в `backend/` и `worker/` через `replace`.
- Все зависимости Phase 1 для `backend/` уже добавлены в `backend/go.mod` и `backend/go.sum`, чтобы исключить конфликты между агентами 1–4.
- `backend/internal/domain/` (плоские сущности от предыдущего этапа) сохранён и компилируется без конфликтов с `backend/internal/domain/shared/`.

## Блокеры / запросы на изменение общих контрактов
- Нет.

## Последняя верификация
- Команда: `(cd gen/go && go build ./... && go vet ./...) && (cd backend && go test -race -v ./... && go vet ./... && go build ./cmd/server && CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 go build ./cmd/server) && sqlc compile && sqlc vet`
- Результат: PASS (все юнит-тесты с `-race`, `go vet`, сборка Linux amd64 и кросс-компиляция FreeBSD amd64, `sqlc compile` и `sqlc vet` зелёные; 0 лишних комментариев).
