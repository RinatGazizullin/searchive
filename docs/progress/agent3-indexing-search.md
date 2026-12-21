# Progress: agent3-indexing-search

- **Status:** `done`
- **Branch:** `feature/agent3-indexing-search` (от `develop`, Git Flow)
- **Last commit:** pending coordinator integration
- **Updated at:** `2026-12-21 17:17`

## Чек-лист
- [x] 3.1. In-memory non-blocking broadcast `JobNotifier` и захват задач `FetchNextJob` (`UC-10`, `REL-4`)
  - Файлы: `backend/internal/domain/indexing/{models,repository,text}.go`, `backend/internal/application/indexing/{notifier,worker_service}.go`, `backend/internal/infrastructure/postgres/indexing_repo.go`
  - Тесты: `backend/internal/domain/indexing/text_test.go`, `backend/internal/application/indexing/{notifier_test,worker_service_test}.go`
- [x] 3.2. `PublishResult` + `DeduplicationService` (`FR-10`, `REL-5`, `REL-6`, `REL-10`, `FR-24`)
  - Файлы: `backend/internal/application/indexing/{deduplication,worker_service}.go`, `backend/internal/infrastructure/postgres/indexing_repo.go`
  - Тесты: `backend/internal/application/indexing/worker_service_test.go`
- [x] 3.3. `SearchService` (`SearchFiles` + `DeleteAutoTag`, `UC-1`, `UC-11`, `FR-6`, `FR-37..FR-40`, `REL-3`)
  - Файлы: `backend/internal/application/indexing/search_service.go`, `backend/internal/infrastructure/postgres/indexing_repo.go`
  - Тесты: `backend/internal/application/indexing/search_service_test.go`
- [x] 3.4. gRPC-сервер `ContentWorkerServer`, интерсептор аутентификации `SEC-5` (`subtle.ConstantTimeCompare`), маппинг ошибок + `bufconn`-тесты
  - Файлы: `backend/internal/transport/grpc/{auth_interceptor,errors,worker_server}.go`
  - Тесты: `backend/internal/transport/grpc/worker_server_test.go`
- [x] 3.5. Фоновый планировщик `MaintenanceScheduler` (`ExpireStaleRecords`, `PurgeExpiredTrashedNodes`), `AdminJobsService` (`FR-34`), HTTP-хендлеры `/api/search`, `/api/files/{fileId}/auto-tags/{tag}`, `/_admin/api/jobs`, `/_admin/api/jobs/{jobId}/retry`
  - Файлы: `backend/internal/infrastructure/scheduler/maintenance.go`, `backend/internal/application/indexing/admin_jobs_service.go`, `backend/internal/transport/http/{search_handler,admin_jobs_handler}.go`
  - Тесты: `backend/internal/infrastructure/scheduler/maintenance_test.go`, `backend/internal/application/indexing/admin_jobs_service_test.go`, `backend/internal/transport/http/{search_handler_test,admin_jobs_handler_test}.go`

## Принятые решения и важные детали
- Ключи производных артефактов снапшота детерминированы по `snapshotID` (`previews/snapshot_<id>.jpg`, `fulltext/snapshot_<id>.txt`), так как `PublishResultRequest` передаёт булевы флаги `preview_uploaded` и `full_text_uploaded`.
- `WorkerService.PublishResult` проверяет несоответствие `actual_size != expected_size` (при `expected_size > 0`): фиксирует ошибку в `processing_job` через `FailProcessingJob` с коммитом транзакции и возвращает `ValidationError` (`codes.InvalidArgument`).
- Идемпотентность `REL-5` обеспечена как на проверке статуса `done` до транзакции, так и при конкурентной гонке `CompleteProcessingJob` (повторная проверка статуса после отката).
- `IndexingRepository.SearchAccessibleFiles` подгружает `preview_object_key` батчем одним запросом `WHERE id = ANY($1)` для исключения N+1; `SearchService` мягко деградирует при недоступности `ObjectSigner` (`REL-3`).
- `IndexingRepository` реализует оба контракта: `domain/indexing.Repository` и `scheduler.MaintenanceRepository`.
- При дедупликации (`FR-10`), возврате зависших задач (`ExpireStaleRecords`), очистке корзины (`PurgeExpiredTrashedNodes`) и ручном перезапуске (`RetryJob`) вызывается `JobNotifier.Notify()` для немедленного пробуждения воркеров.
- Проверено отсутствие комментариев (`//`, `/*`) во всех созданных `.go` файлах и строгое соблюдение владения файлами.

## Блокеры / запросы на изменение общих контрактов
- Нет.

## Последняя верификация
- Команда: `cd backend && go test -count=1 -race -v ./... && go vet ./...`
- Результат: PASS (все пакеты и тесты зелёные, `-race` и `go vet` без предупреждений, 0 комментариев в коде).
