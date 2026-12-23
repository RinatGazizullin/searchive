# Progress: agent4-collab-mod-activity

- **Status:** `done`
- **Branch:** `feature/agent4-collab-mod-activity` (от `develop`, Git Flow; интеграция выполняется координатором)
- **Last commit:** pending coordinator commit/merge
- **Updated at:** `2026-12-21 14:25`

## Чек-лист
- [x] 4.1. Контекст `activity` — домен, Postgres-репозиторий, сервис (`application.ActivityRecorder`, `GetSyncFeed`, `ListFileActivity`, `ListProjectActivity`, `ListGlobalActivity`, `ListAdminLoginAudit`) + тесты (`backend/internal/domain/activity/{model,repository}.go`, `backend/internal/application/activity/{service,service_test}.go`, `backend/internal/infrastructure/postgres/activity_repo.go`)
- [x] 4.2. Приглашения (`FR-16..FR-18`, `UC-3`) — отправка с проверками прав и запретом `admin` на узел, транзакционное принятие (`UpdateInvitationStatus` + `UpsertProjectMember`/`UpsertNodeRole` + уведомление), отклонение, отзыв, списки входящих/проектных приглашений (`backend/internal/domain/collaboration/{model,repository,model_test}.go`, `backend/internal/application/collaboration/{service,service_test}.go`, `backend/internal/infrastructure/postgres/collaboration_repo.go`)
- [x] 4.3. Запросы доступа (`FR-19`, `UC-4`, `SEC-11`) — проверка отсутствия текущих прав, 24-часовой кулдаун после последнего `declined` (`*shared.CooldownError`), уведомление владельцу и админам, транзакционное одобрение с `granted_role`, отклонение, списки проектных и собственных запросов (`backend/internal/application/collaboration/{service,service_test}.go`, `backend/internal/infrastructure/postgres/collaboration_repo.go`)
- [x] 4.4. Комментарии к версиям (`FR-20`, `UC-5`) — создание к `snapshot_id` с проверкой `comment+` на файл, редактирование и удаление автором или админом проекта, списки комментариев по файлу и по снапшоту (`backend/internal/application/collaboration/{service,service_test}.go`, `backend/internal/infrastructure/postgres/collaboration_repo.go`)
- [x] 4.5. Модерация (`FR-31`, `UC-13`) — подача жалоб пользователями и гостями, очередь, claim, транзакционное вынесение вердикта с валидацией инвариантов (`dismissed`, `action_taken`, несовместимость `author_warned`/`author_banned`, `content_removed`/`content_restored`) и реальными эффектами (`content_removed`, `content_restored`, `author_banned` + отзыв сессий, `author_warned`, `reporter_warned`) (`backend/internal/domain/moderation/{model,repository,model_test}.go`, `backend/internal/application/moderation/{service,service_test}.go`, `backend/internal/infrastructure/postgres/moderation_repo.go`)
- [x] 4.6. In-memory token-bucket rate limiter middleware (`SEC-11`) и HTTP-хендлеры по `api/openapi.yaml` + `httptest` тесты (`backend/internal/transport/http/middleware/{ratelimit,ratelimit_test}.go`, `backend/internal/transport/http/{invitations,requests,comments,moderation,activity,admin_audit}_handler{,_test}.go`)

## Текущий шаг
- Все пункты 4.1–4.6 завершены, покрыты тестами и проверены (`go test -race -v ./...`, `go vet ./...`, `gofmt`, проверка отсутствия комментариев в `.go`).

## Принятые решения и важные детали
- Все неэкспортируемые вспомогательные функции в `internal/infrastructure/postgres/{activity,collaboration,moderation}_repo.go` и `internal/transport/http/*_handler.go` имеют контекстные префиксы, чтобы исключить коллизии имён при слиянии с другими агентами Phase 1.
- Для подсчёта непрочитанных целевых уведомлений относительно `notifications_read_at` и проверки 24-часового кулдауна по последнему `declined` запросу используются параметризованные SQL-запросы через `postgres.ExecutorFromContext(ctx, pool)` (без изменения `sql/` и `sqlc/`).
- HTTP-хендлеры используют узкие интерфейсы сервисов, напрямую совместимые с конкретными `*Service` из `internal/application/{activity,collaboration,moderation}`, и готовы к подключению в `cmd/server/main.go` на Phase 3A.
- `TokenBucketLimiter` поддерживает ключи `KeyByUserOrIP` и `KeyByIP`, выставляет заголовок `Retry-After` и отвечает стандартным `429 RATE_LIMITED` без фоновых горутин (ленивая очистка устаревших бакетов по `EntryTTL`).

## Блокеры / запросы на изменение общих контрактов
- Нет.

## Последняя верификация
- Команда: `cd backend && go test -race -v ./... && go vet ./...`
- Результат: PASS (все пакеты и тесты зелёные, `go vet` без замечаний, 0 комментариев в созданных `.go` файлах).
