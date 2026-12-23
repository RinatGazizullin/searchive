# План реализации проекта «Серчи» (Searchive)

> **Назначение документа:** единый источник истины для параллельной разработки силами 3–6 агентов (и участников команды), восстановления контекста после сброса лимитов и контроля качества на всех этапах.
>
> **Источники требований:**
> - Спецификация требований: `docs/srs/main.typ`
> - Схема БД и логика PostgreSQL: `sql/ddl.sql`, `sql/constraints.sql`, `sql/index.sql`, `sql/funct.sql`, `sql/safe.sql`
> - Запросы `sqlc`: `sql/queries/*.sql` и `sqlc.yaml`
> - Политика коммитов и релизов: `cog.toml`

---

## 1. Правила работы агентов и восстановление после сброса лимитов

### 1.1. Запрет на «ужимание» под лимит (No Corner-Cutting Policy)

Если агент чувствует приближение лимита контекста, токенов или времени сессии:
1. **КАТЕГОРИЧЕСКИ ЗАПРЕЩЕНО** срезать углы, пропускать тесты, оставлять заглушки/`TODO`/`panic("not implemented")`, отключать линтеры или упрощать обработку ошибок и проверки прав ради того, чтобы «успеть закрыть трек».
2. **ПРАВИЛЬНОЕ ПОВЕДЕНИЕ:** довести до чистого состояния текущую атомарную подзадачу, прогнать тесты, сделать валидный коммит по Conventional Commits, записать подробный статус в свой файл `docs/progress/<agent-id>.md` и остановиться. Следующий запуск агента (после сброса лимитов) продолжит точно с того же места без потери качества.
3. **Размер шага (Checkpoint Cadence):** фиксировать коммит и обновлять `docs/progress/<agent-id>.md` после каждой завершённой логической подзадачи (1–3 use case / 1–4 файла), а не в самом конце всей ветки.

### 1.2. Протокол «холодного старта» (Cold-Start Resume Protocol)

Каждый агент при запуске (как при первом старте, так и после сброса лимитов) **обязан** выполнить следующие шаги до написания первой строчки кода:
1. Прочитать в `docs/plan.md`:
   - Разделы **1, 2, 3** (правила, архитектура, коммиты);
   - Секцию **своего агента** (зона владения файлами, чек-лист, критерии приёмки).
2. Прочитать свой файл прогресса `docs/progress/<agent-id>.md` (если его ещё нет — создать по шаблону из `docs/progress/README.md`).
3. Проверить состояние репозитория и контрактов:
   - `git status` и `git log -n 15 --oneline`
   - При необходимости сверить актуальные контракты: `proto/worker/v1/worker.proto`, `api/openapi.yaml`, `backend/internal/domain/shared/`, `backend/internal/application/tx.go`, `sql/queries/*.sql`.
4. Запустить локальную верификацию своего модуля (`go test ./...` / `ctest` / `npm run build`), чтобы убедиться, что база зелёная.
5. Взять **первый незавершённый пункт** из чек-листа и работать по циклу:
   `код → тесты → линтер/сборка → коммит (Conventional Commits) → обновление docs/progress/<agent-id>.md`.

### 1.3. Изоляция файлов и ветвление (Git Flow)

В проекте используется **Git Flow** в связке с **Conventional Commits** (`cog.toml` с `ignore_merge_commits = true` и `branch_whitelist = ["main"]`):
- **Постоянные ветки:**
  - `main` — только стабильные релизные версии (здесь ставятся теги `v*` через `cog bump`);
  - `develop` — основная интеграционная ветка разработки.
- **Временные ветки:**
  - `feature/<agent-id>` (или `feature/<agent-id>-<topic>`) — рабочая ветка агента, ответвляется от `develop` и вливается обратно в `develop` через `git merge --no-ff` (PR в `develop`);
  - `release/vX.Y.Z` — ветка подготовки релиза из `develop` (Phase 3: wiring, E2E, фиксы), после проверки вливается в `main` (с тегом `vX.Y.Z`) и обратно в `develop`;
  - `hotfix/<topic>` — срочные исправления от `main`, вливаются в `main` и `develop`.
- **Жёсткое правило владения:** агент изменяет **только** файлы из своей секции «Владение файлами».
- Если агенту требуется изменение в общих файлах (`proto/`, `api/openapi.yaml`, `sql/`, `backend/internal/domain/shared/`, `cmd/server/`), он **не правит их самовольно** в обход контракта, а:
  - либо фиксирует запрос в секции `Блокеры / запросы на изменение контракта` своего `docs/progress/<agent-id>.md` (для координатора / Phase 3);
  - либо согласовывает точечный PR в `develop` до продолжения.
- Файл прогресса у каждого агента свой (`docs/progress/<agent-id>.md`) — конфликтов по логам прогресса не возникает.

### 1.4. Стиль кода: без комментариев

- **Не писать комментарии в коде** (Go, TypeScript/TSX, C++, SQL, shell): никаких поясняющих комментариев, пересказов логики, декоративных разделителей (`// ---`), doc-комментариев «для галочки» и закомментированного кода.
- Код должен читаться сам за счёт точных имён пакетов, типов, методов и переменных (Ubiquitous Language).
- **Единственное исключение — обязательные машиночитаемые директивы компиляторов и кодогенераторов:** `//go:embed`, `//go:build`, `-- name:` для `sqlc`, `-- +goose Up` / `-- +goose Down` для миграций и shebang (`#!/bin/sh`).

---

## 2. Conventional Commits (согласовано с `cog.toml`)

В репозитории настроен Cocogitto (`cog.toml`) с git-хуками `commit-msg` (`cog verify`) и `pre-push` (`cog check`). Все агенты обязаны строго соблюдать формат:

```text
<type>(<scope>): <краткое описание в повелительном наклонении, нижний регистр, без точки>

[опциональное тело: зачем сделано, ссылки на требования FR/SEC/REL/UC]
```

**Допустимые `type` (из `cog.toml`):**
- `feat` — новая функциональность (повышает minor);
- `fix` — исправление ошибки (повышает patch);
- `perf` — оптимизация производительности (повышает patch);
- `refactor` — рефакторинг без изменения внешнего поведения;
- `test` — добавление/исправление тестов;
- `build` — зависимости, `go.mod`, `package.json`, `CMakeLists.txt`, `Dockerfile`;
- `ci` — `.github/workflows/*`, проверки CI/CD;
- `docs` — документация, `docs/plan.md`, `docs/progress/*`, OpenAPI-описание;
- `chore` — вспомогательные скрипты, конфиги, рутина;
- `style` — форматирование;
- `revert` — откат коммита.

**Рекомендуемые `scope`:**
`db`, `proto`, `openapi`, `shared`, `identity`, `workspace`, `storage`, `indexing`, `collaboration`, `moderation`, `activity`, `worker`, `frontend`, `deploy`, `ci`, `progress`.

**Примеры правильных коммитов:**
- `feat(proto): define worker FetchJob and PublishResult gRPC contract`
- `feat(storage): implement presigned upload ticket lifecycle and quota guard`
- `feat(indexing): add deduplication service on PublishResult`
- `test(workspace): cover SEC-10 role hierarchy invariants`
- `ci(helios): add FreeBSD amd64 cross-compile and rsync deploy workflow`
- `docs(progress): checkpoint agent2 after version restore implementation`

**Правило атомарности и Git Flow:**
- Внутри `feature/*` веток каждый коммит оформляется по Conventional Commits, компилируется и не ломает тесты.
- Слияние завершённой фичи в `develop` выполняется merge-коммитом (`--no-ff`) в стиле Git Flow (в `cog.toml` включено `ignore_merge_commits = true`, так что `cog check` корректно пропускает merge-коммиты).
- В `main` попадают только релизы из `release/vX.Y.Z` или `hotfix/*`.

---

## 3. Архитектурный консенсус (зафиксированные решения)

### 3.1. Бэкенд (`backend/` — Модульный монолит + прагматичный DDD)
- **Стек:** Go 1.26, `chi/v5` (REST), `grpc-go` + Protobuf 3 (gRPC для воркера), `pgx/v5` + `pgxpool` (пул 10 соединений), `sqlc` (`backend/internal/repository/sqlc`), `goose` (миграции вшиты через `embed.FS`), `log/slog`, `golang.org/x/crypto/bcrypt`, `minio-go/v7` (офлайн-подпись presigned URL с явным регионом).
- **7 ограниченных контекстов (Bounded Contexts):**
  1. `identity` (Generic) — пользователи, настройки, сессии, квоты (`app_user`, `settings`, `user_session`, `quota`).
  2. `workspace` (Supporting) — проекты, участники, роли, `AuthorizationService` (RBAC), передача владения (`project`, `project_member`, `roles_in_node`, `ownership_transfer`).
  3. `storage` (Core) — дерево папок, файлы, корзина, пользовательские теги, тикеты загрузки, версии, блобы, блокировки (`file_node`, `user_tag`, `ticket`, `blob`, `snapshot`, `file_lock`).
  4. `indexing` (Core) — очередь обработки, gRPC-шлюз воркера, дедупликация, извлечённый контент, полнотекстовый поиск (`processing_job`, `file_content`).
  5. `collaboration` (Supporting) — приглашения, запросы доступа (кулдаун 24ч), комментарии к версиям (`invitation`, `access_request`, `file_comment`).
  6. `moderation` (Supporting) — жалобы, очередь и вердикты модерации (`abuse_report`).
  7. `activity` (Generic) — журнал событий, лента синхронизации и уведомлений, аудит входов админов (`activity_log`).
- **Слои:**
  - `internal/domain/<ctx>/` — чистый Go (ноль импортов `chi`, `pgx`, `sqlc`, `minio`, `pb`). Сущности, VO, доменные ошибки, интерфейсы портов/репозиториев.
  - `internal/application/<ctx>/` — Use Cases (Command/Query handlers), `TxManager` (Unit of Work), кросс-контекстные доменные сервисы.
  - `internal/infrastructure/` — `postgres/` (адаптеры поверх `sqlc` + трансляция `PgError` в доменные ошибки + `TxManager`), `objectstore/` (ACL к `minio-go`), `security/` (`bcrypt`, криптостойкие токены `>= 128 bit`), `scheduler/` (`expire_stale_records` + `purge_expired_trashed_nodes`).
  - `internal/transport/` — `http/` (chi, DTO, auth/rate-limit middleware, SPA `embed.FS`) и `grpc/` (тонкие мапперы `pb <-> application`, токен-интерсептор `SEC-5`, long-polling `FetchJob` 30с с in-memory сигналом).
- **Граница Domain vs PostgreSQL:**
  - Домен проверяет права (`AuthorizationService`), переходы статусов и бизнес-валидацию;
  - PostgreSQL (`sql/safe.sql`, `sql/funct.sql`, `sql/constraints.sql`) гарантирует конкурентную атомарность (`FOR UPDATE` на квоте и локах, счётчик `blob.ref_count`, авто-постановка `process_snapshot`/`delete_blob`).
  - Read-path (`SearchAccessibleFiles`, `GetUserSyncFeed`, списки) использует лёгкий CQRS — плоские Read-модели из `sqlc`.
  - Внутри `TxManager` при наличии `actorUserID` можно задавать `SET LOCAL app.current_user_id` либо явно писать события с `user_id`/`target_user_ids` через `activity.Recorder`.

### 3.2. Узел хранения и обработки (`worker/`)
- **Go-оболочка:** gRPC-клиент (`FetchJob`/`PublishResult` с backoff), скачивание исходника и загрузка превью/полного текста по presigned URL, пул дочерних процессов C++ (2 воркера по умолчанию) с автоматическим перезапуском при падении процесса (`CONS-3`).
- **Модуль на C++20 (CMake):** Poppler (PDF), libzip + pugixml (DOCX/ODT), libjpeg-turbo + libpng, Exiv2 (EXIF), ONNX Runtime + MobileNetV3 ImageNet-1k (до 5 auto-tags), Tesseract 5 (`rus+eng` OCR, включая PDF без текстового слоя `FR-41`), OpenSSL (потоковый SHA-256). Частичный сбой шага не валит всю задачу (`REL-10`).
- Запакован в multi-stage `Dockerfile` вместе с моделями и запускается рядом с `MinIO` + `Caddy` (HTTPS + CORS) + `autossh`-туннелем до gRPC-порта на `helios`.

### 3.3. Фронтенд (`frontend/`)
- **Стек:** React 19, TypeScript 5, Vite 7, `@tanstack/react-query`, `zustand` (только клиентский UI-стейт и очередь загрузок `uploadStore`), `react-router` v7, `Tailwind CSS v4` + `shadcn/ui` + `lucide-react` + `sonner`, `react-hook-form` + `zod`.
- **Модули (упрощённый FSD):** `app/`, `pages/`, `modules/{identity,workspace,storage,indexing,collaboration,moderation,activity}/`, `shared/`.
- **Сборка:** `frontend/dist` встраивается в `backend/web/dist` через `//go:embed`.
- **Важно:** дизайн и интерактивные макеты UI согласуются **отдельно (Пользователь + Координатор)** до старта Phase 2 (генерации UI-экранов фронтенда).

### 3.4. Целевое окружение деплоя
- **`helios` (`se.ifmo.ru:2222`):** `FreeBSD 14.5-STABLE amd64`, нет Docker/Go/Node, `PostgreSQL 18.3` на хосте `pg` (БД `studs`, **обязательно отдельная схема `searchive`** чтобы не пересекаться с другими лабами).
  - Кросс-компиляция в CI: `CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 go build`.
  - Доставка по `rsync`, миграции `./searchive-server migrate up`, супервизор `/usr/sbin/daemon -f -r -R 3 -P supervisor.pid -p server.pid -o server.log`, проверка `/healthz` через `/usr/local/bin/curl`, откат на `.prev` при сбое.
  - Каталог `~/searchive` — `chmod 700`, файл `~/searchive/.env` — `chmod 600`. Порты биндить строго на `127.0.0.1:<высокий_порт>`.
- **Узел обработки (VPS):** Docker Compose (`minio`, `caddy`, `worker` из GHCR, `autossh` с ограниченным ключом `restrict,port-forwarding,permitopen="127.0.0.1:<grpc_port>"`).

---

## 4. Граф фаз и распараллеливание (3–6 агентов)

```text
 [Phase 0: Контракты и фундамент]   ← 1 агент (последовательный барьер)
                │
   ┌────────────┼────────────┬────────────┬────────────┬────────────┐
   ▼            ▼            ▼            ▼            ▼            ▼
[Agent 1]    [Agent 2]    [Agent 3]    [Agent 4]    [Agent 5]    [Agent 6]
Identity &   Storage &    Indexing,    Collab, Mod  Worker       DevOps &
Workspace    MinIO ACL    gRPC, Search & Activity   (Go + C++)   CI/CD
   └────────────┴────────────┴────────────┴────────────┴────────────┘
                                    │
         ┌──────────────────────────┴──────────────────────────┐
         ▼                                                     ▼
 [UI-макеты: Пользователь + Координатор]        [Phase 3A: Backend Wiring]
         │                                       (cmd/server, роуты,
         ▼                                        интеграционные тесты)
 [Phase 2: Frontend (2–3 агента)]                              │
   - Agent F1: AppShell, Auth, Projects, Inbox                 │
   - Agent F2: Drive, UploadManager, FileDetail, Search        │
   - Agent F3: Moderation, Admin Panel, Sync Engine            │
         │                                                     │
         └──────────────────────────┬──────────────────────────┘
                                    ▼
       [Phase 3B: E2E (UC-1..UC-15), go:embed, релиз на helios + VPS]
```

> **Масштабирование числа агентов:**
> - **6 агентов в Phase 1:** каждый из Agent 1..6 запускается одновременно.
> - **3–4 агента в Phase 1:** объединить `Agent 1 + Agent 4` (поддерживающие контексты) и/или `Agent 5 + Agent 6` (внешний узел + CI/CD), сохраняя те же чек-листы и границы файлов.

---

## 5. Детальные задания по фазам и агентам

### Phase 0: Фундамент и контракты (1 агент — выполняется первым)

**Файл прогресса:** `docs/progress/phase0.md`
**Цель:** зафиксировать все общие интерфейсы, контракты и кодогенерацию, чтобы агенты Phase 1 могли работать параллельно без конфликтов.

**Владение файлами:**
- `proto/worker/v1/worker.proto`, `gen/go/worker/v1/**`, `buf.yaml` / `buf.gen.yaml` (или скрипт генерации `protoc`)
- `api/openapi.yaml`
- `migrations/00001_init.sql` (собранная из `sql/ddl.sql`, `sql/constraints.sql`, `sql/index.sql`, `sql/funct.sql`, `sql/safe.sql` с поддержкой схемы `searchive` и `goose` Up/Down)
- `backend/go.mod`, `backend/go.sum`
- `backend/internal/repository/sqlc/**` (результат `sqlc generate`)
- `backend/internal/domain/shared/**`
- `backend/internal/application/tx.go`
- `backend/internal/infrastructure/postgres/{pool.go,tx.go,errors.go}`
- `backend/internal/infrastructure/config/config.go`
- `backend/internal/transport/http/{response.go,errors.go}`
- `backend/cmd/server/main.go` (каркас с подкомандами `serve` и `migrate up|down|status`, graceful shutdown, `/healthz`)
- `backend/web/embed.go` (заглушка `dist/.gitkeep` до Phase 2)
- `.gitignore` (добавить `.env`, `.env.*`, `!.env.example`, `backend/bin/`, `frontend/node_modules/`, `frontend/dist/`, `worker/build/`)

**Чек-лист Phase 0:**
- [ ] **0.1. Миграции и `sqlc`:**
  - Собрать `migrations/00001_init.sql` для `goose` из `sql/ddl.sql`, `sql/constraints.sql`, `sql/index.sql`, `sql/funct.sql`, `sql/safe.sql`.
  - Проверить накатывание на `compose.yaml` (`postgres:18`) в отдельной схеме `searchive`.
  - Запустить `sqlc generate` и закоммитить `backend/internal/repository/sqlc/`.
  - *Коммит:* `feat(db): add goose initial migration and generate sqlc repository`
- [ ] **0.2. gRPC-контракт (`proto/worker/v1/worker.proto`):**
  - Описать сервис `ContentWorkerService` с вызовами:
    - `FetchJob(FetchJobRequest) returns (FetchJobResponse)` (job_id, job_type `PROCESS_SNAPSHOT | DELETE_BLOB`, snapshot_id, file_kind, mime_type, source_download_url, preview_upload_url, full_text_upload_url, delete_url, lease_seconds);
    - `PublishResult(PublishResultRequest) returns (PublishResultResponse)` (job_id, success, error_message, sha256, actual_size, preview_uploaded, full_text_uploaded, snippet_text, full_text, auto_tags[], taken_at, camera_model, latitude, longitude).
  - Сгенерировать Go-код в `gen/go/worker/v1/` (переиспользуется в `backend/` и `worker/`).
  - *Коммит:* `feat(proto): define worker gRPC service and generate Go bindings`
- [ ] **0.3. REST API контракт (`api/openapi.yaml`):**
  - Описать все маршруты, схемы запросов/ответов, коды ошибок (`QUOTA_EXCEEDED`, `FILE_LOCKED` с полями держателя, `ACCESS_DENIED_REQUESTABLE`, `COOLDOWN_ACTIVE`, `CONFLICT`, `VALIDATION_ERROR`), заголовки/куки сессий, отдельный префикс админки (`SEC-8`).
  - Покрыть все UC-1..UC-15 и FR-1..FR-41.
  - *Коммит:* `docs(openapi): specify full REST API contract for Searchive`
- [ ] **0.4. Shared Kernel, `TxManager`, Postgres errors, Config, каркас `cmd/server`:**
  - `domain/shared`: типы ID, `Role` (`viewer < comment < redactor < admin` + методы `AtLeast`, `CanManage`), `SystemRole` (`user`, `moderator`, `admin`), sentinel-ошибки (`ErrNotFound`, `ErrForbidden`, `ErrUnauthorized`, `ErrConflict`, `ErrValidation`, `ErrQuotaExceeded`, `ErrFileLocked`, `ErrInvalidTransition`, `ErrRateLimited`, `ErrStorageUnavailable`), контекст текущего актора (`Actor`).
  - `application/tx.go`: интерфейс `TxManager { WithinTransaction(ctx, fn) error }` + интерфейсы кросс-контекстных портов (`AccessChecker`, `QuotaReader`, `ActivityRecorder`, `JobNotifier`).
  - `infrastructure/postgres/`: `pgxpool` (макс. 10 коннектов, `search_path`), `TxManager` с пробросом `pgx.Tx` через `context.Context`, маппер `PgError` (`P0001`, `P0002`, `23505`, `23503`, `23514`) → доменные ошибки.
  - `transport/http/{response.go,errors.go}`: единый JSON-формат ответов/ошибок.
  - `cmd/server/main.go`: CLI `serve` + `migrate`, чтение `.env`/env, `/healthz`, `slog` JSON, graceful shutdown.
  - *Коммит:* `feat(shared): scaffold backend foundation, TxManager, and Postgres error mapping`

**Критерий завершения Phase 0:** `go test ./...` и `go build ./cmd/server` зелёные; `migrate up` на чистом Postgres 18 проходит; `proto` и `openapi.yaml` зафиксированы в `develop`.

---

### Phase 1: Параллельная разработка (6 независимых агентов)

---

#### Agent 1 (`agent1-identity-workspace`): Identity, Quota, Projects & RBAC

**Файл прогресса:** `docs/progress/agent1-identity-workspace.md`
**Требования:** `FR-12`, `FR-25..FR-30`, `FR-32`, `FR-35`, `FR-36`, `SEC-1`, `SEC-2`, `SEC-4`, `SEC-7`, `SEC-9`, `SEC-10`, `UC-8`, `UC-9`, `UC-12`, `UC-15`.

**Владение файлами:**
- `backend/internal/domain/identity/**`
- `backend/internal/domain/workspace/**`
- `backend/internal/application/identity/**`
- `backend/internal/application/workspace/**`
- `backend/internal/infrastructure/postgres/identity_repo.go`
- `backend/internal/infrastructure/postgres/workspace_repo.go`
- `backend/internal/infrastructure/security/**`
- `backend/internal/transport/http/middleware/auth.go`
- `backend/internal/transport/http/auth_handler.go`
- `backend/internal/transport/http/users_handler.go`
- `backend/internal/transport/http/quota_handler.go`
- `backend/internal/transport/http/projects_handler.go`

**Чек-лист задач:**
- [ ] **1.1. Security primitives (`infrastructure/security/`):**
  - `bcrypt` хэширование/проверка паролей (`SEC-4`), криптостойкий генератор токенов сессий и ключей объектов `>= 128 bit` (`SEC-9`), SHA-256 хэш токена для `user_session.token_hash`.
  - Юнит-тесты.
- [ ] **1.2. Контекст `identity` (Domain + Application + Repo):**
  - Регистрация (создание пользователя + базовая квота по умолчанию 2 ГБ в одной транзакции), логин (создание `user_session`), логаут (`RevokeUserSession`), смена пароля с подтверждением текущего и **принудительным отзывом всех сессий** (`FR-35`, `SEC-7`).
  - Профиль, настройки (`settings.theme`), отметка прочтения уведомлений (`MarkNotificationsRead`), сводка квоты (`GetUserQuotaSummary`).
  - Админские операции (`FR-32`, `UC-15`): список пользователей с фильтрами, `SetUserDisabled` (+ отзыв всех сессий при блокировке), смена `system_role`, изменение базовой и временной квоты (возвращать предупреждение/флаг, если новая квота < `used_bytes`).
  - Реализация порта `QuotaReader`.
- [ ] **1.3. Контекст `workspace` — Проекты и `AuthorizationService`:**
  - CRUD проектов, переключение `private`/`public` (`FR-30`), список своих / участника / публичных проектов (для гостей `UC-9`).
  - Управление участниками (`project_member`) и точечными правами на узлы (`roles_in_node`) со строгой проверкой матрицы прав и `SEC-10` (админ проекта не может менять роль владельца или другого админа).
  - Центральный `AuthorizationService` (реализация порта `AccessChecker`): `EffectiveProjectRole`, `EffectiveNodeRole`, `RequireProjectRole`, `RequireNodeRole`, `RequireSystemRole`, поддержка гостевого `viewer` для `public`-проектов (`SEC-1`, `SEC-2`).
- [ ] **1.4. `ProjectTransferService` (`OwnershipTransfer`, `UC-12`, `FR-29`):**
  - Создание предложения передачи (только владелец), отзыв, отклонение, принятие:
    - В одной транзакции: `LockUserForQuota(toUser)` → проверка `GetProjectStorageBytes <= available_bytes` → смена `project.owner_id` → `TransferProjectExclusiveBlobs` → обработка `ListProjectSharedBlobs` (копирование объекта через порт `ObjectCopier` / создание новых `blob` на нового владельца и перепривязка `snapshot`) → выдача бывшему владельцу роли `redactor` → запись события в `activity.Recorder`.
- [ ] **1.5. HTTP-слой и middleware (`auth`, `users`, `quota`, `projects`):**
  - Middleware: опциональная аутентификация (для публичных проектов), обязательная аутентификация (`HttpOnly; SameSite=Lax` cookie + Bearer), `RequireSystemRole(moderator|admin)`, аудит `admin.login` (`SEC-6`).
  - Хендлеры по `api/openapi.yaml` + тесты (`httptest` + интеграционные с Postgres).

**Критерий приёмки Agent 1:** все юнит- и интеграционные тесты `identity` и `workspace` зелёные; `SEC-1`, `SEC-2`, `SEC-7`, `SEC-10`, `UC-8`, `UC-9`, `UC-12`, `UC-15` покрыты тестами.

---

#### Agent 2 (`agent2-storage-core`): Storage, Versions, Locks, Blobs & MinIO ACL

**Файл прогресса:** `docs/progress/agent2-storage-core.md`
**Требования:** `FR-1..FR-5`, `FR-8..FR-13`, `FR-21..FR-23`, `SEC-3`, `SEC-9`, `REL-3`, `REL-7`, `REL-8`, `REL-9`, `CONS-6`, `UC-2`, `UC-6`, `UC-7`.

**Владение файлами:**
- `backend/internal/domain/storage/**`
- `backend/internal/application/storage/**`
- `backend/internal/infrastructure/postgres/storage_repo.go`
- `backend/internal/infrastructure/objectstore/minio_signer.go`
- `backend/internal/transport/http/files_handler.go`
- `backend/internal/transport/http/uploads_handler.go`
- `backend/internal/transport/http/versions_handler.go`
- `backend/internal/transport/http/locks_handler.go`

**Чек-лист задач:**
- [ ] **2.1. ACL к MinIO (`infrastructure/objectstore/minio_signer.go`):**
  - Реализация интерфейсов `ObjectSigner` (`PresignUpload`, `PresignDownload`, `PresignDelete`) и `ObjectCopier` (для shared blobs при передаче проекта) на базе `minio-go/v7`.
  - Явное задание региона в конфиге, чтобы генерация presigned URL работала **офлайн** без сетевого запроса к MinIO с `helios`, плюс корректный `Content-Length` / срок действия (`SEC-3`).
  - Валидация доступности и маппинг сетевых ошибок в `ErrStorageUnavailable` (`REL-3`).
- [ ] **2.2. Дерево узлов, корзина и пользовательские теги (`storage`):**
  - Создание папки, листинг содержимого папки (`ListFolderChildren`), путь (`GetFilePath`), переименование, перемещение (защита от циклов + `chk_file_node_name_safe`), перемещение в корзину (`TrashFileNode`), список корзины, восстановление (`RestoreFileNode`), окончательное удаление (`DeleteFileNode`).
  - Запрет операций над узлами с предком в корзине (`HasTrashedAncestor`).
  - Добавление/удаление `user_tag` с вызовом пересборки `search_vector` (`RebuildLatestSnapshotSearchVector`).
- [ ] **2.3. Блокировки редактирования (`FR-21..FR-23`, `UC-6`):**
  - Захват/продление через `AcquireFileLock` (2 часа по умолчанию), снятие держателем (`ReleaseFileLockByHolder`), принудительное снятие владельцем/админом проекта (`ForceReleaseFileLock` + уведомление держателю через `activity.Recorder`).
  - Детальная доменная ошибка `FileLockedError` (кто и до какого времени держит блокировку).
- [ ] **2.4. 3-шаговая загрузка (`InitUpload`, `CompleteUpload`, `CancelUpload` — `UC-2`, `FR-12`, `REL-7`):**
  - `InitUpload`: проверка права `redactor+` → если `target_file_id != nil`, проверка отсутствия чужой активной блокировки (иначе `423 FileLockedError` до начала передачи!) → генерация криптостойкого `object_key` (`SEC-9`) → `CreateUploadTicket` (триггер резервирует квоту владельца; при нехватке уведомляем владельца, если грузит не он — `FR-12`) → выдача подписанного `PUT` URL.
  - `CompleteUpload`: в одной транзакции → `CompleteUploadTicket` → создание `file_node` (если новый файл) → `CreateBlob` → `CreateSnapshot` (триггер автоинкрементирует `version`, увеличивает `ref_count`, создаёт `processing_job` и пишет `snapshot.created`) → автоснятие блокировки держателя (`FR-22`) → сигнал `JobNotifier.Notify()` для gRPC long-polling.
  - Скачивание версии и превью: проверка права `viewer+` → выдача подписанного `GET` URL (`SEC-3`).
- [ ] **2.5. Линейная история и восстановление версий (`FR-8`, `FR-9`, `UC-7`, `CONS-6`):**
  - Список версий файла (`ListFileSnapshots`) + статус обработки последнего снапшота.
  - `RestoreVersion`: проверка `redactor+` и отсутствия чужой блокировки → создание нового `snapshot` со ссылкой на `blob_id` выбранной версии (квота не тратится, `ref_count` растёт триггером) → постановка задачи индексации / копирование `file_content`.
- [ ] **2.6. HTTP-хендлеры (`files`, `uploads`, `versions`, `locks`) + тесты:**
  - Покрытие гонок (параллельная загрузка версий, блокировка, превышение квоты).

**Критерий приёмки Agent 2:** все сценарии `UC-2`, `UC-6`, `UC-7`, `FR-8..FR-13`, `FR-21..FR-23` проходят юнит- и интеграционные тесты; `minio_signer` протестирован без сетевого доступа.

---

#### Agent 3 (`agent3-indexing-search`): Indexing, gRPC Server, Deduplication, Search & Maintenance

**Файл прогресса:** `docs/progress/agent3-indexing-search.md`
**Требования:** `FR-4..FR-7`, `FR-10`, `FR-34`, `FR-37..FR-41`, `SEC-2`, `SEC-5`, `REL-2`, `REL-4..REL-6`, `REL-8..REL-10`, `PERF-1`, `UC-1`, `UC-10`, `UC-11`.

**Владение файлами:**
- `backend/internal/domain/indexing/**`
- `backend/internal/application/indexing/**`
- `backend/internal/infrastructure/postgres/indexing_repo.go`
- `backend/internal/infrastructure/scheduler/maintenance.go`
- `backend/internal/transport/grpc/**`
- `backend/internal/transport/http/search_handler.go`
- `backend/internal/transport/http/admin_jobs_handler.go`

**Чек-лист задач:**
- [ ] **3.1. `JobNotifier` и захват задач (`FetchJob` — `UC-10`, `REL-4`):**
  - In-memory неблокирующий широковещательный сигнал (`JobNotifier`) для пробуждения ждущих `FetchJob`.
  - Use case `FetchNextJob`: пробует `AcquireNextProcessingJob(lease=5m)`; если задач нет — ждёт до 30с (`ctx.Done()` / сигнал `JobNotifier` / резервный тикер 3с).
  - При получении `process_snapshot` генерирует presigned URL: `GET` исходного блоба, `PUT` превью, `PUT` полного текста. При `delete_blob` — `DELETE` URL объекта.
- [ ] **3.2. `PublishResult` + `DeduplicationService` (`FR-10`, `REL-5`, `REL-6`, `REL-10`):**
  - **Идемпотентность (`REL-5`):** если `job.status == 'done'`, вернуть успех повторно без дублирования данных; если `job.status != 'acquired'` (lease истёк) — корректно отклонить.
  - При ошибке от воркера → `FailProcessingJob` (backoff 30s * 2^(n-1), до 5 попыток `REL-6`).
  - При успехе `process_snapshot` в одной транзакции:
    1. Обновить `blob.hash` и фактический `size` (`UpdateBlobHashAndSize`).
    2. **Дедупликация в пределах владельца (`FR-10`):** `FindDuplicateBlobByOwnerAndHash`; если найден существующий блоб — `SwitchSnapshotBlob` (триггер `trg_snapshot_sync_blob_ref` обнулит `ref_count` дубликата и поставит `delete_blob`!).
    3. `UpdateSnapshotArtifacts` (`preview_object_key`, `full_text_object_key`).
    4. `UpsertFileContent` (построение взвешенного русско-английского `tsvector` + сохранение `snippet_text` до 4 КБ, `auto_tags`, EXIF).
    5. `CompleteProcessingJob` + уведомление автора версии через `activity.Recorder` (`FR-24`).
  - При успехе `delete_blob`: `CompleteProcessingJob` + `DeleteBlobByID` (если `ref_count == 0`).
- [ ] **3.3. Поиск и управление авто-тегами (`UC-1`, `UC-11`, `FR-37..FR-40`):**
  - `SearchFiles`: валидация фильтров (`query`, `file_kind`, `taken_from`, `taken_to`, `tags`, `limit`) → `SearchAccessibleFiles` (единый SQL с проверкой прав `SEC-2`) → выдача превью presigned URL (с мягкой деградацией при `REL-3`) + флаг подсветки сниппета.
  - `DeleteAutoTag`: проверка права `redactor+` на файл → удаление тега из `file_content.auto_tags` → пересборка `search_vector` (аккуратно, не теряя проиндексированный текст).
- [ ] **3.4. gRPC-сервер (`transport/grpc/`) и аутентификация воркера (`SEC-5`):**
  - Unary interceptor проверки секретного токена (`authorization: Bearer <WORKER_GRPC_TOKEN>`) с constant-time сравнением (`subtle.ConstantTimeCompare`).
  - Тонкие мапперы `workerpb <-> application/indexing` + маппинг доменных ошибок в gRPC status codes.
- [ ] **3.5. Фоновый планировщик (`infrastructure/scheduler/maintenance.go`) и админ-очередь (`FR-34`):**
  - Тикер (раз в 30–60с): вызов `ExpireStaleRecords` (истечение локов, тикетов `REL-9`, приглашений, трансферов, возврат зависших задач `REL-4`) и раз в час `PurgeExpiredTrashedNodes` (корзина старше N дней, по умолчанию 30).
  - HTTP-хендлеры `/api/search`, `/api/files/{id}/auto-tags/{tag}` и админские `/api/admin/jobs`, `POST /api/admin/jobs/{id}/retry` (`FR-34`).

**Критерий приёмки Agent 3:** gRPC-тесты (`bufconn`) на `FetchJob` long-polling, `SEC-5`, идемпотентность `REL-5`, дедупликацию `FR-10`, backoff `REL-6`, поиск с правами `SEC-2` и `UC-1`/`UC-11`.

---

#### Agent 4 (`agent4-collab-mod-activity`): Collaboration, Moderation & Activity/Sync

**Файл прогресса:** `docs/progress/agent4-collab-mod-activity.md`
**Требования:** `FR-14..FR-20`, `FR-24`, `FR-31`, `FR-33`, `SEC-6`, `SEC-11`, `USE-6`, `UC-3`, `UC-4`, `UC-5`, `UC-13`, `UC-14`.

**Владение файлами:**
- `backend/internal/domain/{collaboration,moderation,activity}/**`
- `backend/internal/application/{collaboration,moderation,activity}/**`
- `backend/internal/infrastructure/postgres/{collaboration,moderation,activity}_repo.go`
- `backend/internal/transport/http/middleware/ratelimit.go`
- `backend/internal/transport/http/invitations_handler.go`
- `backend/internal/transport/http/requests_handler.go`
- `backend/internal/transport/http/comments_handler.go`
- `backend/internal/transport/http/moderation_handler.go`
- `backend/internal/transport/http/activity_handler.go`
- `backend/internal/transport/http/admin_audit_handler.go`

**Чек-лист задач:**
- [ ] **4.1. Контекст `activity` (журнал, синхронизация, уведомления — `FR-14`, `FR-15`, `FR-24`, `FR-33`, `SEC-6`):**
  - Реализация порта `ActivityRecorder` (`Record(ctx, Event)` → `CreateActivityLog`).
  - `GetSyncFeed(userID, since, limit)` → возвращает события из `get_user_sync_feed` + подсчёт непрочитанных относительно `notifications_read_at` + новую отметку `server_time` для следующего опроса.
  - `ListFileActivity` (`FR-15`, с проверкой прав на файл), `ListProjectActivity`, `ListGlobalActivity` (`FR-33`, только `admin`), `ListAdminLoginAudit` (`SEC-6`, `UC-14`, только `admin`).
- [ ] **4.2. Приглашения (`FR-16..FR-18`, `UC-3`):**
  - Отправка приглашения (на проект или конкретный `node_id` с проверкой: для узла роль != `admin`, отправитель — владелец/админ проекта, получатель != отправитель).
  - Принятие приглашения в одной транзакции: `UpdateInvitationStatus('accepted')` → `UpsertProjectMember` (если `node_id == nil`) или `UpsertNodeRole` (если `node_id != nil`) → уведомление отправителю.
  - Отклонение получателем, отзыв отправителем, список входящих (`Inbox`) и проектных приглашений.
- [ ] **4.3. Запросы доступа (`FR-19`, `UC-4`, `SEC-11`):**
  - Создание запроса доступа (проверка, что у заявителя нет прав; проверка **24-часового кулдауна** после последнего `declined` к тому же ресурсу; уведомление владельцу и админам проекта).
  - Одобрение с выбором `granted_role` (в транзакции выдача прав + уведомление заявителю) и отклонение.
  - Rate-limiting middleware (`SEC-11`) для запросов доступа и жалоб (per-IP / per-user token bucket в памяти).
- [ ] **4.4. Комментарии к версиям (`FR-20`, `UC-5`):**
  - Создание комментария к конкретному `snapshot_id` (проверка права `comment+` на файл), редактирование/удаление автором или админом проекта, списки комментариев по версии и по всему файлу.
- [ ] **4.5. Модерация (`FR-31`, `UC-13`):**
  - Подача жалобы на публичный проект/файл (доступна пользователям и гостям с rate-limit `SEC-11`).
  - Очередь жалоб (`ListAbuseReportQueue`), взятие в работу (`ClaimAbuseReport`), вынесение вердикта (`ResolveAbuseReport`) с реальным применением мер в одной транзакции:
    - `content_removed` → перевод публичного проекта в `private` (или сокрытие/удаление ресурса);
    - `author_banned` → `SetUserDisabled(true)` + отзыв сессий;
    - `author_warned` / `reporter_warned` → запись предупреждения + уведомление владельцу/заявителю;
    - Проверка инвариантов (`dismissed` → пустые actions, несовместимость `author_warned` и `author_banned`).
- [ ] **4.6. HTTP-хендлеры + юнит/интеграционные тесты всех сценариев `UC-3`, `UC-4`, `UC-5`, `UC-13`, `UC-14`.**

**Критерий приёмки Agent 4:** все тесты зелёные; rate-limit `SEC-11`, кулдаун 24ч, транзакционное принятие приглашений/запросов и применение мер модерации проверены тестами.

---

#### Agent 5 (`agent5-worker-cpp`): Обработчик контента (Go Wrapper + C++20 Processor)

**Файл прогресса:** `docs/progress/agent5-worker-cpp.md`
**Требования:** `FR-4`, `FR-10`, `FR-13`, `FR-37..FR-41`, `SEC-5`, `REL-2`, `REL-4`, `REL-6`, `REL-10`, `PERF-3`, `PERF-4`, `CONS-3..CONS-5`, `CONS-8`, `UC-10`.

**Владение файлами:**
- `worker/**` (полностью: `go.mod`, `cmd/worker/`, `internal/`, `processor/` на C++20 + `CMakeLists.txt`, `Dockerfile`, `testdata/`)

**Чек-лист задач:**
- [ ] **5.1. Межпроцессный протокол Go ↔ C++ (`worker/processor/` + `worker/internal/runner/`):**
  - Долгоживущий дочерний C++-процесс (модели Tesseract и ONNX загружаются один раз при старте!).
  - Простой строгий framing по `stdin`/`stdout` (например, length-prefixed JSON или NDJSON с отдельным `stderr` под логи): запрос `{input_path, file_kind, mime_type, preview_out_path, full_text_out_path}`, ответ `{sha256, actual_size, snippet_text, auto_tags, exif, warnings, error}`.
  - Супервизор в Go: пул из `N` воркеров (по умолчанию 2), тайм-аут на файл, при крэше/OOM дочернего процесса — возврат ошибки по текущей задаче и мгновенный рестарт процесса (`CONS-3`).
- [ ] **5.2. C++20 модуль обработки (`worker/processor/`, CMake):**
  - Потоковый SHA-256 через OpenSSL (фиксированный буфер, без загрузки всего файла в RAM).
  - Документы (`CONS-4`):
    - Plain text (UTF-8 очистка/нормализация);
    - DOCX и ODT (`libzip` + `pugixml`);
    - PDF (`Poppler`): извлечение текстового слоя + превью первой страницы (`FR-13`) + fallback на OCR страниц без текстового слоя (`FR-41`).
  - Изображения (`CONS-5`):
    - Декодирование JPEG/PNG (`libjpeg-turbo`, `libpng`), генерация превью (`FR-13`), даунскейл до 2000px по длинной стороне перед OCR;
    - EXIF (`Exiv2`): `taken_at`, `camera_model`, `latitude`, `longitude` (`FR-39`);
    - OCR (`Tesseract 5`, языки `rus+eng`, `FR-37`);
    - Классификация (`ONNX Runtime` + `MobileNetV3` ImageNet-1k, локальный словарь тегов, до 5 тегов выше порога уверенности — `FR-38`, `CONS-8`).
  - **Частичный успех (`REL-10`):** отсутствие EXIF, нераспознанный текст или отсутствие тегов выше порога **не** считаются ошибкой — возвращается всё, что удалось извлечь.
- [ ] **5.3. Go gRPC-оболочка (`worker/cmd/worker/`, `worker/internal/client/`):**
  - Клиент к `gen/go/worker/v1` с передачей `WORKER_GRPC_TOKEN` в gRPC metadata (`SEC-5`), экспоненциальный backoff при обрыве связи с `helios`.
  - Потоковое скачивание исходника во временный файл по `source_download_url`, запуск C++-процессора, загрузка `preview` и `full_text` по `PUT` URL, отправка `PublishResult` (с ретраем при сетевой ошибке, т.к. сервер идемпотентен `REL-5`).
  - Обработка `DELETE_BLOB` задач (`HTTP DELETE` по подписанной ссылке без вызова C++).
  - Автоочистка временных файлов после каждой задачи.
- [ ] **5.4. `Dockerfile` + автотесты на фикстурах (`worker/testdata/`):**
  - Multi-stage `Dockerfile` (сборка C++20 + сборка Go + финальный образ с `tesseract-ocr-rus`, `tesseract-ocr-eng`, ONNX-моделью MobileNetV3 и словарём классов).
  - CTest + Go-тесты на реальных тестовых файлах (PDF, DOCX, ODT, TXT, JPEG с EXIF и русским/английским текстом, битый файл → проверка переживания крэша без остановки воркера).

**Критерий приёмки Agent 5:** `docker build ./worker` успешен; тесты на всех форматах `CONS-4`/`CONS-5` + битом файле зелёные; время обработки укладывается в `PERF-3`.

---

#### Agent 6 (`agent6-devops-ci`): CI/CD, FreeBSD `helios` Deploy & VPS Stack

**Файл прогресса:** `docs/progress/agent6-devops-ci.md`
**Требования:** `CONS-1`, `CONS-2`, `CONS-7`, `SEC-5`, `SEC-8`, `REL-1`.

**Владение файлами:**
- `.github/workflows/ci.yml`
- `.github/workflows/deploy.yml`
- `deploy/helios/deploy.sh`
- `deploy/helios/service.sh` (start/stop/restart/status/logs через `/usr/sbin/daemon`)
- `deploy/helios/.env.example`
- `deploy/worker-node/compose.prod.yaml`
- `deploy/worker-node/Caddyfile`
- `deploy/worker-node/.env.example`
- `deploy/worker-node/tunnel/Dockerfile` (или `autossh` конфиг)
- `Makefile` (удобные цели локальной разработки: `db-up`, `migrate`, `sqlc`, `proto`, `test`, `build-helios`)

**Чек-лист задач:**
- [ ] **6.1. Скрипты деплоя для `helios` (FreeBSD 14.5 amd64):**
  - `deploy/helios/service.sh`: POSIX `/bin/sh` (совместимый с FreeBSD `sh`, без bash-измов!), загрузка `$HOME/searchive/.env`, проверка прав `600`, запуск через `/usr/sbin/daemon -f -r -R 3 -P supervisor.pid -p server.pid -o server.log`.
  - `deploy/helios/deploy.sh`: `migrate up` → бэкап в `.prev` → атомарный `mv .new` → `service.sh restart` → healthcheck `curl -sf http://127.0.0.1:$HTTP_PORT/healthz` → автооткат на `.prev` при сбое.
  - `deploy/helios/push-local.sh`: резервный скрипт ручной выкатки с ноутбука на случай, если GitHub Runner ограничен по сети к `se.ifmo.ru:2222`.
- [ ] **6.2. Инфраструктура узла хранения и обработки (`deploy/worker-node/`):**
  - `compose.prod.yaml`: `minio` (healthcheck + init bucket + CORS-конфиг), `caddy` (HTTPS Let's Encrypt), `worker` (`ghcr.io/rinatgazizullin/searchive-worker`), `ssh-tunnel` (`autossh` на `se.ifmo.ru:2222` с инструкцией по `restrict,port-forwarding,permitopen` в `authorized_keys`).
  - `Caddyfile` с корректными CORS-заголовками для `PUT`/`GET` presigned URLs.
- [ ] **6.3. GitHub Actions CI (`ci.yml`):**
  - Триггеры (Git Flow): `push` в `develop`, `main`, `release/**`, `hotfix/**` и `pull_request` в `develop` и `main`.
  - Джобы: `commits` (`cog check`), `database` (Postgres 18 + миграции + `sqlc diff`), `backend` (`golangci-lint` + `go test -race`), `frontend` (`tsc` + `eslint` + `vite build`), `worker` (сборка C++/Go + тесты).
- [ ] **6.4. GitHub Actions CD (`deploy.yml`):**
  - Триггер: тег `v*` и `workflow_dispatch`.
  - Сборка `frontend/dist` → кросс-компиляция `CGO_ENABLED=0 GOOS=freebsd GOARCH=amd64 go build` → публикация в GitHub Release → деплой на `helios` (по `rsync` + `deploy.sh`, с опциональным флагом отключения при закрытом доступе).
  - Сборка и публикация `worker` в GHCR → деплой по SSH на VPS (`docker compose pull && up -d`).
- [ ] **6.5. `Makefile` и проверка синтаксиса:**
  - Проверка всех shell-скриптов через `shellcheck` и YAML через валидацию.

**Критерий приёмки Agent 6:** `shellcheck` чистый; `compose.prod.yaml` проходит `docker compose config`; `ci.yml` и `deploy.yml` валидны и готовы к первому прогону.

---

### Гейт перед Phase 2: Дизайн и макеты UI (Пользователь + Координатор)

> **ВАЖНО:** Агенты не приступают к вёрстке экранов фронтенда до утверждения макетов пользователем!
>
> После написания этого плана Пользователь и Координатор совместно согласуют и зафиксируют макеты в `docs/design/` (визуальный стиль, сетка `USE-1`, терминология `USE-2`, макеты ключевых экранов: Диск/папки, Карточка файла с версиями/комментариями/тегами/EXIF, Поиск, Единый Inbox, Модерация, Админка).

---

### Phase 2: Фронтенд (2–3 параллельных агента после утверждения макетов)

После того как `docs/design/` и `api/openapi.yaml` утверждены, фронтенд (`frontend/`) распараллеливается на 3 трека:

1. **Agent F1 (`frontend-shell-identity`):**
   - Каркас Vite 7 + React 19 + TS 5 + Tailwind v4 + `shadcn/ui` + `lucide-react` + `sonner` + `TanStack Query` + `React Router v7` + `openapi-typescript` генерация типов.
   - `shared/` (API-клиент, единое форматирование `USE-3`, иерархия ролей), `app/` (`AppShell`, темы `system`/`light`/`dark`), `modules/identity` (логин, регистрация, смена пароля, настройки, квота), `modules/workspace` (списки проектов, участники, роли с `SEC-10`, передача владения `UC-12`, публичный гостевой просмотр `UC-9`).
2. **Agent F2 (`frontend-drive-search`):**
   - `modules/storage` (дерево папок, хлебные крошки, корзина, пользовательские теги, бейджи блокировок `USE-5`, `UploadManager` на Zustand + XHR-прогресс в MinIO + предзагрузочная обработка `423`/`413`, линейная история и восстановление версий `UC-7`).
   - `modules/indexing` (единый поиск с URL-фильтрами `UC-1`/`UC-11`, подсветка сниппетов + fallback за пределами 4 КБ, превью изображений, разделение `auto_tags`/`user_tags` `FR-40` + удаление авто-тега, EXIF, деградация при `REL-2`/`REL-3`).
3. **Agent F3 (`frontend-collab-admin`):**
   - `modules/collaboration` (приглашения `UC-3`, экран `403 -> Запрос доступа` `UC-4`, комментарии к версиям `UC-5`).
   - `modules/activity` (`useSyncFeed` поллинг `/api/sync` раз в 30с + реактивная инвалидация кэша `TanStack Query` + единый `Inbox` с бейджем `USE-6` + журнал файла `FR-15`).
   - `modules/moderation` (форма жалобы + очередь модератора `UC-13`) и lazy-чанк админки `/_admin` (`SEC-8`, `UC-14`, `UC-15`, `FR-33`, `FR-34`).

---

### Phase 3: Интеграция, сквозная сборка и E2E-проверка (1 координатор / финальный агент)

**Файл прогресса:** `docs/progress/phase3-integration.md`

**Чек-лист Phase 3:**
- [ ] **3.1. Wiring в `backend/cmd/server/main.go` и `transport/http/router.go`:**
  - Собрать все репозитории, доменные сервисы, use case'ы, HTTP-роутеры, gRPC-сервер, `scheduler/maintenance.go` и `web/embed.go` в едином Composition Root.
- [ ] **3.2. Сборка `frontend/dist` → `backend/web/dist` и проверка `go:embed` SPA fallback.**
- [ ] **3.3. Сквозной E2E-прогон всех прецедентов из `docs/srs/main.typ`:**
  - Основные: `UC-1` (поиск документа), `UC-2` (загрузка + фоновая обработка), `UC-3` (приглашение к папке), `UC-4` (запрос доступа + кулдаун), `UC-5` (комментарий к версии), `UC-6` (блокировка и редактирование), `UC-7` (восстановление версии без расхода квоты), `UC-8` (состав проекта + `SEC-10`), `UC-9` (публичный проект гостем), `UC-10` (воркер `FetchJob`/`PublishResult` + дедупликация), `UC-11` (поиск изображения + удаление авто-тега).
  - Дополнительные: `UC-12` (передача проекта), `UC-13` (модерация), `UC-14` (аудит входов админа), `UC-15` (изменение квоты).
  - Отказоустойчивость: падение C++-модуля на битом файле, остановка воркера (`REL-2`), недоступность MinIO (`REL-3`), истечение lease (`REL-4`) и тикета (`REL-9`).
- [ ] **3.4. Выкатка и дымовая проверка на `helios` (FreeBSD 14.5) + VPS (MinIO + Worker + SSH-туннель).**
- [ ] **3.5. Релиз по Git Flow:** оформить `release/v0.1.0` из `develop`, влить `--no-ff` в `main` и `develop`, поставить тег через `cog bump` на `main`.

---

## 6. Сводная матрица верификации (Definition of Done для каждого агента)

Перед тем как перевести свой файл `docs/progress/<agent-id>.md` в статус `done`, агент обязан подтвердить:
1. Нет комментариев в коде (кроме обязательных машинных директив вроде `//go:embed`, `-- name:`, `-- +goose`), `TODO`, заглушек и закомментированных проверок.
2. Все новые файлы лежат строго в зоне владения агента.
3. Все коммиты в ветке `feature/<agent-id>` проходят `cog verify` (Conventional Commits), ветка готова к `--no-ff` merge в `develop` по Git Flow.
4. Код компилируется и проходит профильные проверки:
   - Backend Go: `go test -race ./...` и `golangci-lint run` (или `go vet ./...`);
   - Worker: `ctest` + `go test -race ./...` + `docker build`;
   - Frontend: `npx tsc --noEmit` + `npm run lint` + `npm run build`;
   - DevOps: `shellcheck` + `docker compose config`.
5. В `docs/progress/<agent-id>.md` перечислены все выполненные пункты, команды проверки и их результат.
