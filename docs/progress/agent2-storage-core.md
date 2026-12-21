# Progress: agent2-storage-core

- **Status:** `done`
- **Branch:** `feature/agent2-storage-core` (от `develop`, Git Flow; интеграция координатором)
- **Last commit:** `pending coordinator integration`
- **Updated at:** `2026-12-21 17:20`

## Чек-лист
- [x] 2.1. ACL к MinIO (`backend/internal/infrastructure/objectstore/minio_signer.go`, `minio_signer_test.go`): реализация `application.ObjectSigner` (`PresignUpload` с подписанным `Content-Length`, `PresignDownload`, `PresignDelete`) и `application.ObjectCopier` (`CopyObject`) на базе `minio-go/v7` с явным `Region` (офлайн-подпись без сетевых вызовов), поддержкой `PublicURL` (схема/хост/префикс пути) и маппингом сетевых ошибок в `shared.ErrStorageUnavailable` (`REL-3`).
- [x] 2.2. Дерево узлов, корзина и пользовательские теги (`backend/internal/domain/storage/**`, `backend/internal/infrastructure/postgres/storage_repo.go`, `backend/internal/application/storage/{service,nodes}.go`): `CreateFolder`, `ListFolderChildren`, `GetNodeDetails` (путь, роль, теги, активная блокировка, последний снапшот, контент, статус обработки), `RenameNode`, `MoveNode` (с защитой от циклов и `HasTrashedAncestor`), `UpdateNode`, `TrashNode`, `ListTrash`, `RestoreNode`, `DeleteNodePermanently`, `AddUserTag`/`RemoveUserTag` с пересборкой `RebuildLatestSnapshotSearchVector`.
- [x] 2.3. Блокировки редактирования (`backend/internal/application/storage/locks.go`): `AcquireLock` (TTL 2ч по умолчанию, `shared.FileLockedError` с именем держателя и `expires_at`), `ReleaseLock`, `ForceReleaseLock` (только владелец/админ проекта, уведомление держателя через `ActivityRecorder`).
- [x] 2.4. 3-шаговая загрузка, скачивание и превью (`backend/internal/application/storage/uploads.go`): `InitUpload` (проверка `redactor+`, проверка отсутствия чужой блокировки и корзины до выдачи тикета, криптостойкий `object_key` 192 бит `crypto/rand`, `CreateUploadTicket`, обогащение `QuotaExceededError` и уведомление владельца проекта при чужой загрузке, откат тикета при ошибке подписи), `CompleteUpload` (транзакционная перепроверка блокировки, создание `file_node`, `CompleteUploadTicket`, `CreateBlob` на владельца проекта, `CreateSnapshot` с `version=nil`, автоснятие блокировки держателя `FR-22`, сигнал `JobNotifier.Notify()`), `CancelUpload`, `GetDownloadURL`, `GetPreviewURL`.
- [x] 2.5. Линейная история и восстановление версий (`backend/internal/application/storage/versions.go`): `ListVersions`, `RestoreVersion` (`redactor+`, запрет при чужой блокировке, создание нового `snapshot` с переиспользованием `blob_id` без расхода квоты, уведомление `JobNotifier.Notify()`).
- [x] 2.6. HTTP-хендлеры (`backend/internal/transport/http/{files,uploads,versions,locks}_handler.go`) по `api/openapi.yaml` + юнит- и `httptest`-тесты (`*_test.go`), включая проверку гонок под `-race`.

## Текущий шаг (чтобы следующий запуск продолжил без потерь)
- Все задачи 2.1–2.6 полностью реализованы и покрыты тестами.
- В рабочей копии отсутствуют незавершённые пункты или заглушки.

## Принятые решения и важные детали
- `MinIOSigner` создаёт отдельный `presignClient` с хостом/схемой `PublicURL` и `BucketLookupPath`, чтобы SigV4-подпись `Host` совпадала с публичным адресом без обращения к сети (явный `Region`, по умолчанию `us-east-1`).
- В `storage_repo.go` все запросы выполняются через `QueriesFromContext(ctx, r.pool)` и `MapError`, обеспечивая прозрачное участие в `TxManager.WithinTransaction`.
- Проверка циклов иерархии выполняется как на уровне домена/сервиса (`checkHierarchyCycle`), так и на уровне триггера PostgreSQL (`trg_file_node_check_hierarchy`).
- `FilesHandler`, `UploadsHandler`, `VersionsHandler`, `LocksHandler` принимают узкие интерфейсы сервисов, которым удовлетворяет `*appstorage.Service` (проверено compile-time assertions в тестах), что упрощает wiring в Phase 3.

## Блокеры / запросы на изменение общих контрактов
- Нет. Все существующие контракты (`domain/shared`, `application/tx.go`, `sqlc`, `api/openapi.yaml`) достаточны и соблюдены без изменений.

## Последняя верификация
- Команда: `cd backend && go test -race -v ./... && go vet ./...`
- Результат: PASS (все пакеты и тесты, включая гонки и офлайн-подпись MinIO, зелёные; 0 комментариев в созданных `.go` файлах).
