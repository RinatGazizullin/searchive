# Progress: agent1-identity-workspace

- **Status:** `done`
- **Branch:** `feature/agent1-identity-workspace` (coordinator integration)
- **Updated at:** `2026-12-21`

## Чек-лист
- [x] **1.1. Security primitives (`infrastructure/security/`):**
  - Файлы: `backend/internal/infrastructure/security/{password.go,token.go,security_test.go}`
  - Реализованы `BcryptHasher` (`SEC-4`), `TokenGenerator` (`>= 128 bit` для session tokens и object keys `SEC-9`, SHA-256 hex для `user_session.token_hash`).
- [x] **1.2. Контекст `identity` (Domain + Application + Repo):**
  - Файлы: `backend/internal/domain/identity/{entity.go,repository.go,validation.go}`, `backend/internal/infrastructure/postgres/identity_repo.go`, `backend/internal/application/identity/{service.go,service_test.go}`
  - Реализованы Register (с базовой квотой 2 ГБ по умолчанию в транзакции), Login, Logout, AdminLogin с аудитом `admin.login` (успехи и отказы `SEC-6`), AuthenticateSession, ChangePassword с отзывом всех сессий (`FR-35`/`SEC-7`), профиль, настройки, активные сессии (с проверкой владения), `MarkNotificationsRead`, `QuotaSummary`, админские операции над пользователями и квотами с флагом `over_quota` (`FR-32`/`UC-15`), реализация `application.QuotaReader`.
- [x] **1.3. Контекст `workspace` — Проекты, участники, права узлов и `AuthorizationService`:**
  - Файлы: `backend/internal/domain/workspace/{entity.go,repository.go,validation.go}`, `backend/internal/infrastructure/postgres/workspace_repo.go`, `backend/internal/application/workspace/{authorization.go,service.go,service_test.go}`
  - Реализован `AuthorizationService` (интерфейс `application.AccessChecker`: владелец / участник / точечная роль узла / гостевой `viewer` на публичных проектах, возврат `ErrAccessDeniedRequestable` для аутентифицированных пользователей без доступа к приватным ресурсам `UC-4`, `SEC-1`/`SEC-2`).
  - Реализованы CRUD проектов, переключение видимости и удаление (только владелец), участники и точечные роли узлов со строгим соблюдением `SEC-10`.
- [x] **1.4. `ProjectTransferService` (`OwnershipTransfer`, `FR-29`, `UC-12`):**
  - Файлы: `backend/internal/application/workspace/{transfer.go,transfer_test.go}`
  - Реализованы ListIncoming, Create, Decline, Revoke и транзакционный Accept (`LockUserForQuota` → проверка `GetProjectStorageBytes <= available_bytes` → `ResolveOwnershipTransfer` → `UpdateProjectOwner` → `TransferProjectExclusiveBlobs` → копирование `ListProjectSharedBlobs` через `ObjectCopier` с дедупликацией по `blob_id` и `SwitchSnapshotBlob` → назначение бывшему владельцу роли `redactor` → запись события в `ActivityRecorder`, а при нехватке квоты — `QuotaExceededError` и уведомление обеих сторон).
- [x] **1.5. HTTP-слой и middleware (`auth`, `users`, `quota`, `projects`):**
  - Файлы: `backend/internal/transport/http/middleware/{auth.go,auth_test.go}`, `backend/internal/transport/http/{auth_handler.go,auth_handler_test.go,users_handler.go,users_handler_test.go,quota_handler.go,quota_handler_test.go,projects_handler.go,projects_handler_test.go}`
  - Реализованы `OptionalAuth`, `RequireAuth`, `RequireSystemRole` с поддержкой cookie `searchive_session` (`HttpOnly; SameSite=Lax`) и Bearer-токена, а также все маршруты OpenAPI с `RegisterRoutes` и `httptest`-тестами.

## Принятые решения и важные детали
- `AdminLogin` журналирует через `ActivityRecorder` как успешные, так и неуспешные попытки входа (`admin.login`) с `username`, `ip_address`, `user_agent`, `success` и `reason` в `details` (`SEC-6`, `UC-14`).
- В `workspace_repo.go` методы `GetProjectMember`, `UpsertProjectMember`, `UpdateProjectMemberRole`, `GetNodeRole` и `UpsertNodeRole` обогащают результат данными пользователя (`username`, `first_name`, `second_name`), чтобы соответствовать OpenAPI-схемам.
- В `Accept` при передаче владения `UpdateProjectOwner` выполняется до `SwitchSnapshotBlob`, чтобы триггер `trg_snapshot_sync_blob_ref` видел нового владельца проекта при перепривязке скопированных разделяемых блобов.
- Все 28 созданных `.go`-файлов проверены на отсутствие комментариев (`//`, `/*`, `*/`).

## Блокеры / запросы на изменение общих контрактов
- Нет.

## Последняя верификация
- Команда: `cd backend && go test -count=1 -race -v ./... && go vet ./...`
- Результат: PASS (все пакеты и тесты зелёные, `go vet` без предупреждений, 0 комментариев в созданных `.go`-файлах).
