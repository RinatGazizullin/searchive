# Progress: phase0

- **Status:** `in_progress`
- **Branch:** `feature/phase0` (от `develop`, Git Flow)
- **Last commit:** `a72b908 docs(agents): add plan for agents`
- **Updated at:** `2026-12-21 17:00`

## Чек-лист
- [ ] 0.1. Миграции `goose` (`migrations/00001_init.sql`) и `sqlc`
- [ ] 0.2. gRPC-контракт (`proto/worker/v1/worker.proto`) и Go-биндинги (`gen/go/worker/v1/`)
- [ ] 0.3. REST API контракт (`api/openapi.yaml`)
- [ ] 0.4. Shared Kernel, `TxManager`, Postgres errors, Config, HTTP response/errors, `cmd/server`

## Текущий шаг (чтобы следующий запуск продолжил без потерь)
- Начат этап 0.1: создание `migrations/00001_init.sql` и проверка `sqlc`.

## Принятые решения и важные детали
- Ветка `develop` создана от `domain` (`a72b908`); `feature/phase0` ответвлена от `develop`.
- `migrations/embed.go` + `migrations/go.mod` экспортируют `embed.FS` для встраивания `migrations/*.sql` в бинарник `backend/cmd/server` без дублирования файлов.
- `gen/go/go.mod` предоставляет общий Go-модуль `github.com/ProtosKey/searchive/gen/go` для `backend/` и `worker/`.

## Блокеры / запросы на изменение общих контрактов
- Нет.

## Последняя верификация
- Команда: —
- Результат: в процессе
