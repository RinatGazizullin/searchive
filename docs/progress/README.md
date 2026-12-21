# Журнал прогресса агентов

Каждый агент ведёт собственный файл прогресса `docs/progress/<agent-id>.md`, чтобы исключить merge-конфликты при параллельной работе и обеспечить точное восстановление контекста после сброса лимитов.

## Список файлов прогресса

- `phase0.md` — Phase 0 (контракты, миграции, `sqlc`, `proto`, `openapi`, `shared`, `TxManager`)
- `agent1-identity-workspace.md` — Agent 1 (Identity, Quota, Projects, RBAC, OwnershipTransfer)
- `agent2-storage-core.md` — Agent 2 (Files, Folders, Versions, Locks, Blobs, MinIO ACL)
- `agent3-indexing-search.md` — Agent 3 (Processing Queue, gRPC Server, Deduplication, Search, Maintenance)
- `agent4-collab-mod-activity.md` — Agent 4 (Invitations, Access Requests, Comments, Moderation, Activity/Sync)
- `agent5-worker-cpp.md` — Agent 5 (Go Wrapper + C++20 Processor + Dockerfile)
- `agent6-devops-ci.md` — Agent 6 (GitHub Actions CI/CD, FreeBSD `helios` scripts, VPS Compose)
- `frontend-shell-identity.md` — Phase 2 / Agent F1
- `frontend-drive-search.md` — Phase 2 / Agent F2
- `frontend-collab-admin.md` — Phase 2 / Agent F3
- `phase3-integration.md` — Phase 3 (Wiring, E2E, Release)

## Шаблон файла `docs/progress/<agent-id>.md`

```markdown
# Progress: <agent-id>

- **Status:** `in_progress` | `blocked` | `done`
- **Branch:** `feature/<agent-id>` (от `develop`, Git Flow)
- **Last commit:** `<hash> <type>(<scope>): <message>`
- **Updated at:** `YYYY-MM-DD HH:MM`

## Чек-лист
- [x] X.1. ... (файлы: `...`, тесты: `...`)
- [ ] X.2. ...

## Текущий шаг (чтобы следующий запуск продолжил без потерь)
- Что уже написано в рабочей копии: ...
- Что нужно сделать следующим шагом: ...

## Принятые решения и важные детали
- ...

## Блокеры / запросы на изменение общих контрактов
- Нет / описание конкретного запроса к `proto/`, `openapi.yaml` или `shared/`.

## Последняя верификация
- Команда: `...`
- Результат: PASS / FAIL (краткая сводка)
```
