#import "_common.typ": *

#let stage3_body(level_offset: 0) = [
  #set heading(offset: level_offset)

  = Общая архитектура системы и диаграмма классов

  Серверная часть системы «Серчи» реализована на языке Go (модуль `backend`) с применением слоистой архитектуры (Clean Architecture) и принципа инверсии зависимостей: внутренние пакеты домена и прикладных сервисов зависят исключительно от интерфейсов, а реализации хранения (`PostgreSQL`, `S3/SeaweedFS`) и транспорта (`HTTP chi`, `gRPC`) вынесены во внешние слои. Обработка содержимого файлов выделена в независимый сервис `worker`, состоящий из Go-оболочки (gRPC-клиент и пул процессов) и C++20-процессора (`searchive-processor`).

  - *Слой `internal/domain`* — доменные сущности, перечисления ролей (`RoleViewer` < `RoleComment` < `RoleRedactor` < `RoleAdmin`), типовые ошибки (`ErrNotFound`, `ErrForbidden`, `ErrConflict`, `ErrValidation`, `ErrQuotaExceeded`, `ErrFileLocked`), правила валидации и *интерфейсы репозиториев*.
  - *Слой `internal/application`* — прикладные сервисы бизнес-логики (7 предметных пакетов: `identity`, `workspace`, `storage`, `indexing`, `collaboration`, `moderation`, `activity`), сквозной `TxManager` и `AuthorizationService`.
  - *Слой `internal/infrastructure`* — PostgreSQL-репозитории поверх `pgx/v5` и `sqlc` (`postgres/*_repo.go`), `MinIOSigner` (AWS Signature V4 для S3/SeaweedFS), криптография (`bcrypt`, 256-битные токены сессий) и фоновый `MaintenanceScheduler`.
  - *Слой `internal/transport`* — REST API на `chi/v5` (19 HTTP-хендлеров, 90 маршрутов, включая `GET /api/ws` для реалтайм-обновлений через авторизованный `EventHub`, middleware сессий, системных ролей и token-bucket rate limiter) и gRPC-сервер `WorkerService` (с аутентификацией по секретному токену, `SEC-5`).
  - *Обработчик контента `worker`* — пул C++20-процессов (`ContentProcessor`), общающихся по NDJSON IPC: SHA-256, `Poppler` + `Tesseract OCR` (PDF и сканы), `libzip` + `pugixml` (DOCX/ODT), `libjpeg` + `libpng` + `Leptonica` (все варианты JPEG, включая CMYK/YCCK, progressive, EXIF-ориентацию и фоллбэк форматов), `Exiv2` (EXIF/GPS) и `ONNX Runtime` (ConvNeXt-XLarge (ImageNet-22K→1K, 350M, int8 ONNX) с русско-английскими категориями).

  #figure(
    kind: image,
    block(width: 170mm, height: 130mm, breakable: false, {
      rel_line((26mm, 22mm), (26mm, 34mm), label: "uses", lpos: (27.5mm, 26mm))
      rel_line((85mm, 22mm), (85mm, 34mm), label: "uses", lpos: (86.5mm, 26mm))
      rel_line((142mm, 22mm), (142mm, 34mm), label: "gRPC", lpos: (143.5mm, 26mm))
      rel_line((26mm, 62mm), (26mm, 75mm), label: "depends", lpos: (27.5mm, 66.5mm), dashed: true)
      rel_line((85mm, 62mm), (85mm, 75mm), label: "depends", lpos: (86.5mm, 66.5mm), dashed: true)
      rel_line((142mm, 62mm), (142mm, 75mm), label: "IPC", lpos: (143.5mm, 66.5mm))
      rel_line((26mm, 98mm), (26mm, 108mm), label: "impl", lpos: (27.5mm, 101mm), dashed: true)
      rel_line((85mm, 98mm), (85mm, 108mm), label: "impl", lpos: (86.5mm, 101mm), dashed: true)
      rel_line((115mm, 118mm), (124mm, 118mm), label: "SQL", lpos: (116mm, 114mm))

      uml_class(0mm, 0mm, 54mm, 22mm, "transport/http", "Router & 18 Handlers", [Auth, Users, Quota, Projects \ Files, Uploads, Versions, Locks \ Search, Collab, Moderation, Admin])
      uml_class(58mm, 0mm, 54mm, 22mm, "infrastructure/scheduler", "MaintenanceScheduler", [\+ RunOnce(ctx) \ \+ Start(ctx) (ticker 1m) \ -> expire_stale_records()])
      uml_class(116mm, 0mm, 54mm, 22mm, "transport/grpc", "WorkerServer", [\+ FetchJob(ctx) \ \+ ReportResult(ctx) \ \+ AuthInterceptor(token)])

      uml_class(0mm, 34mm, 54mm, 28mm, "application", "Identity / Workspace / Collab", [IdentityService, QuotaService \ WorkspaceService, AuthzService \ CollaborationService \ ModerationService, ActivityService])
      uml_class(58mm, 34mm, 54mm, 28mm, "application", "Storage & Indexing Services", [StorageService (Nodes, Uploads, \ Versions, Locks) \ SearchService (FTS + Substring) \ WorkerService, AdminJobsService])
      uml_class(116mm, 34mm, 54mm, 28mm, "worker/go", "WorkerRunner & Pool", [GRPCClient, S3HTTPClient \ Pipeline.ProcessJob() \ ProcessPool (NDJSON IPC)])

      uml_class(0mm, 75mm, 54mm, 23mm, "domain / interface", "Repository Interfaces", [IdentityRepo, WorkspaceRepo \ StorageRepo, IndexingRepo \ CollaborationRepo, ModerationRepo])
      uml_class(58mm, 75mm, 54mm, 23mm, "application / interface", "TxManager & ObjectSigner", [\+ WithinTransaction(ctx, fn) \ \+ PresignUpload / Download \ \+ CopyObject / PurgeBucket])
      uml_class(116mm, 75mm, 54mm, 23mm, "worker/cpp20", "ContentProcessor", [ImageCodec, ExifExtractor \ PdfExtractor, DocExtractor \ OcrEngine, ImageClassifier])

      uml_class(0mm, 108mm, 54mm, 20mm, "infrastructure/postgres", "7 Postgres Repositories", [sqlc.Queries + pgxpool.Pool \ \+ mapPgError(err)])
      uml_class(58mm, 108mm, 57mm, 20mm, "infrastructure", "PgTxManager & MinIOSigner", [pgx.Tx in context.Context \ AWS SigV4 Presigner (SeaweedFS)])
      uml_class(124mm, 108mm, 46mm, 20mm, "database", "PostgreSQL 18", [21 tables, 13 triggers \ 9 PL/pgSQL functions])
    }),
    caption: [UML-диаграмма классов и компонентов архитектуры системы «Серчи»],
  )

  = Реализация уровня хранения данных

  == Архитектура доступа к PostgreSQL и объектному хранилищу

  - *Пулинг и регистрация типов*: `infrastructure/postgres/pool.go` инициализирует `pgxpool.Pool` с `search_path = searchive` и в хуке `AfterConnect` регистрирует пользовательский массив ENUM-типов (`moderation_action` / `_moderation_action`) через `conn.LoadType`, обеспечивая типобезопасную работу с `abuse_report.resolution_actions`.
  - *Типобезопасные запросы (`sqlc`)*: SQL-запросы разделены по 7 тематическим файлам в `sql/queries/` (`users.sql`, `projects.sql`, `files.sql`, `versions.sql`, `collaboration.sql`, `moderation_and_audit.sql`, `search_and_processing.sql`), из которых `sqlc` генерирует строго типизированный Go-код в `backend/internal/repository/sqlc/`.
  - *Транзакции (`TxManager`)*: `postgres/tx.go` передаёт `pgx.Tx` через `context.Context`; метод `dbtx(ctx)` в каждом репозитории прозрачно выбирает активную транзакцию либо пул, позволяя прикладным сервисам объединять несколько репозиториев в единую атомарную транзакцию без утечки деталей `pgx` в слой бизнес-логики.
  - *Трансляция ошибок СУБД*: `postgres/errors.go` преобразует коды PostgreSQL (`23505` → `ErrConflict` с именем ограничения, `23503` → `ErrNotFound`/`ErrConflict`, `23514` → `ErrValidation`, `P0001`/`P0002` из PL/pgSQL-функций и триггеров → доменные ошибки квот/блокировок).
  - *Объектное хранилище*: `infrastructure/objectstore/minio_signer.go` формирует подписанные URL стандарта AWS Signature V4 (S3/SeaweedFS) для прямой загрузки/скачивания клиентом (`SEC-3`), серверного копирования объектов и очистки бакета.

  == Использование PL/pgSQL-функций Этапа 2 в уровне хранения

  В полном соответствии с требованием Этапа 3 *все 9 PL/pgSQL-функций*, разработанных на Этапе 2 в `sql/funct.sql`, вызываются напрямую из SQL-запросов уровня хранения без замещения альтернативной логикой в Go:

  #table(
    columns: (1.55fr, 1.5fr, 1.45fr, 1.5fr),
    align: (left + top, left + top, left + top, left + top),
    table.header([*Функция PL/pgSQL (`sql/funct.sql`)*], [*Запрос (`sql/queries/`)*], [*Репозиторий (`postgres/`)*], [*Прикладной сервис*]),
    [`get_user_quota_summary`], [`users.sql` \ (`GetUserQuotaSummary`)], [`identity_repo.go`], [`identity.Service` \ `workspace.Service`],
    [`acquire_file_lock`], [`versions.sql` \ (`AcquireFileLock`)], [`storage_repo.go`], [`storage.Service` (`AcquireLock`)],
    [`acquire_next_processing_job`], [`search_and_processing.sql` \ (`AcquireNextProcessingJob`)], [`indexing_repo.go`], [`indexing.WorkerService` (`FetchNextJob`)],
    [`fail_processing_job`], [`search_and_processing.sql` \ (`FailProcessingJob`)], [`indexing_repo.go`], [`indexing.WorkerService` (`PublishResult`)],
    [`get_file_path`], [`files.sql` \ (`GetFilePath`)], [`storage_repo.go`], [`storage.Service` (`GetNode`)],
    [`build_file_search_vector`], [`search_and_processing.sql` \ (`UpsertFileContent`, `RebuildFileSearchVector`)], [`indexing_repo.go`], [`indexing.WorkerService` \ `storage.Service`],
    [`search_accessible_files`], [`search_and_processing.sql` \ (`SearchAccessibleFiles`)], [`indexing_repo.go`], [`indexing.SearchService` (`Search`)],
    [`expire_stale_records`], [`search_and_processing.sql` \ (`ExpireStaleRecords`)], [`indexing_repo.go`], [`scheduler.MaintenanceScheduler`],
    [`get_user_sync_feed`], [`moderation_and_audit.sql` \ (`GetUserSyncFeed`)], [`activity_repo.go`], [`activity.Service` (`GetSyncFeed`)],
  )

  = Реализация уровня бизнес-логики

  Бизнес-логика распределена по 7 прикладным пакетам в `backend/internal/application/` и полностью покрывает прецеденты первого этапа (`UC-1` – `UC-15`):

  #table(
    columns: (0.75fr, 1.5fr, 1.75fr, 2.0fr),
    align: (left + top, left + top, left + top, left + top),
    table.header([*UC*], [*Бизнес-процесс*], [*Сервис и методы*], [*Ключевые инварианты*]),
    [UC-1 \ UC-11], [Поиск документов и изображений], [`indexing.SearchService.Search`], [Два режима: строгий FTS (`search_accessible_files`) и нестрогий подстрочный поиск; фильтры по `file_kind`, `taken_at`, тегам; проверка прав (`SEC-2`)],
    [UC-2], [Загрузка файла с обработкой], [`storage.Service`: `InitUpload`, `CompleteUpload`, `CancelUpload`], [Резерв квоты через триггер, проверка активной блокировки до передачи (`FR-23`), дедупликация по SHA-256 (`FR-10`), автопостановка в `processing_job`],
    [UC-3], [Приглашение к папке/проекту], [`collaboration.Service`: `Create/Accept/Decline/RevokeInvitation`], [Доступ появляется только после `Accept` (`FR-16`); запрет роли `admin` на отдельный узел; автоистечение через 7 дней (`FR-17`)],
    [UC-4], [Запрос доступа к файлу], [`collaboration.Service`: `Create/Approve/DeclineAccessRequest`], [Rate-limiting (`SEC-11`), суточный cooldown после отклонения, выбор роли при одобрении (`FR-19`)],
    [UC-5], [Комментирование версии], [`collaboration.Service`: `Create/Update/DeleteComment`], [Проверка роли ≥ `comment` при каждом запросе; привязка к `snapshot_id` (`FR-20`)],
    [UC-6], [Редактирование общего файла], [`storage.Service`: `AcquireLock`, `ReleaseLock`], [Вызов `acquire_file_lock`; автоснятие при загрузке новой версии; принудительное снятие владельцем/админом с уведомлением (`FR-22`)],
    [UC-7], [Восстановление версии], [`storage.Service.RestoreVersion`], [Создание нового `snapshot` на прежний `blob_id` без доп. расхода квоты (`FR-9`, `FR-10`)],
    [UC-8], [Состав и роли проекта], [`workspace.Service`, `AuthorizationService`], [Приоритет максимальной роли из проектной и унаследованной роли узла; защита `SEC-10` от изменения роли владельца/другого админа],
    [UC-9], [Публичный проект], [`workspace.Service`, `storage.Service`], [Анонимный (`OptionalAuth`) доступ только на чтение к `public`-проектам (`FR-30`, `SEC-1`)],
    [UC-10], [Фоновая обработка], [`indexing.WorkerService`, `worker` (Go + C++20)], [Аренда задачи через `acquire_next_processing_job`, экспоненциальный ретрай через `fail_processing_job`, идемпотентность (`REL-5`), частичная индексация (`REL-10`)],
    [UC-12], [Передача владения], [`workspace.Service`: `Create/Accept/Decline/RevokeTransfer`], [Проверка свободной квоты получателя (`FR-29`) и атомарный пересчёт владельцев],
    [UC-13], [Модерация жалоб], [`moderation.Service`: `Create/Claim/ResolveReport`], [Временный read-only доступ модератора к ресурсу с жалобой; запрет самобана и бана системного админа; запрет `content_restored` для проектов (исключает перевод приватного проекта в публичный)],
    [UC-14], [Аудит входов в админку], [`identity.Service.AdminLogin`, `activity.Service`], [Фиксация IP, времени, пользователя и результата в `activity_log` (`SEC-6`)],
    [UC-15], [Управление квотами и пользователями], [`identity.Service`: `SetUserQuota`, `SetUserRole`, `SetUserDisabled`], [Отзыв всех сессий при блокировке пользователя или смене пароля (`SEC-7`)],
  )

  = Верификация и тестирование серверного слоя

  Корректность уровней хранения, бизнес-логики и обработчика подтверждена многоуровневым тестированием и CI-пайплайном (`.github/workflows/ci.yml`):

  - *Модульные и контрактные тесты (Go)*: покрывают все пакеты `domain/*`, `application/*`, `infrastructure/*`, `transport/http/*`, `transport/grpc/*` и `worker/internal/*` с включённым детектором гонок (`go test -race`).
  - *Сквозные интеграционные тесты API (`backend/internal/transport/http/api_integration_test.go`)*: проверяют *89 из 89 маршрутов (100% покрытие HTTP API)* на реальном PostgreSQL 18 (включая все триггеры и PL/pgSQL-функции) с автоматическим `t.Cleanup` и проверкой нулевого остатка тестовых данных во всех таблицах.
  - *Модульные тесты C++20-процессора (`worker/processor/tests/processor_test.cpp`)*: `ctest` проверяет SHA-256, UTF-8, DOCX, ODT, PDF (текстовый слой и скан с OCR), PNG, JPEG (стандартный, CMYK, YCCK, progressive, усечённый, с EXIF-ориентацией, с padding до SOI, фоллбэк форматов), `corrupt.bin` и NDJSON IPC.
  - *Статический анализ и кросс-компиляция*: `golangci-lint`, `go vet`, `sqlc compile/vet/diff`, `cog check` и кросс-компиляция бинарного сервера под `GOOS=freebsd GOARCH=amd64` (целевой учебный сервер Helios).
]
