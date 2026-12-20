-- name: CreateUploadTicket :one
INSERT INTO ticket (
    project_id,
    parent_id,
    target_file_id,
    user_id,
    expires_at,
    object_key,
    size,
    file_name
)
VALUES (
    sqlc.arg('project_id'),
    sqlc.narg('parent_id'),
    sqlc.narg('target_file_id'),
    sqlc.arg('user_id'),
    sqlc.arg('expires_at'),
    sqlc.arg('object_key'),
    sqlc.arg('size'),
    sqlc.arg('file_name')
)
RETURNING
    id,
    project_id,
    parent_id,
    target_file_id,
    user_id,
    created_at,
    expires_at,
    status,
    object_key,
    size,
    file_name,
    completed_at;

-- name: GetUploadTicketByID :one
SELECT
    id,
    project_id,
    parent_id,
    target_file_id,
    user_id,
    created_at,
    expires_at,
    status,
    object_key,
    size,
    file_name,
    completed_at
FROM ticket
WHERE id = sqlc.arg('id');

-- name: GetUploadTicketByObjectKey :one
SELECT
    id,
    project_id,
    parent_id,
    target_file_id,
    user_id,
    created_at,
    expires_at,
    status,
    object_key,
    size,
    file_name,
    completed_at
FROM ticket
WHERE object_key = sqlc.arg('object_key');

-- name: MarkTicketUploaded :one
UPDATE ticket
SET status = 'uploaded'
WHERE id = sqlc.arg('id')
  AND status = 'pending'
  AND expires_at > now()
RETURNING
    id,
    project_id,
    parent_id,
    target_file_id,
    user_id,
    created_at,
    expires_at,
    status,
    object_key,
    size,
    file_name,
    completed_at;

-- name: CompleteUploadTicket :one
UPDATE ticket
SET
    status         = 'completed',
    target_file_id = COALESCE(sqlc.narg('target_file_id')::BIGINT, target_file_id),
    completed_at   = now()
WHERE id = sqlc.arg('id')
  AND status IN ('pending', 'uploaded')
  AND expires_at > now()
RETURNING
    id,
    project_id,
    parent_id,
    target_file_id,
    user_id,
    created_at,
    expires_at,
    status,
    object_key,
    size,
    file_name,
    completed_at;

-- name: FailUploadTicket :one
UPDATE ticket
SET status = 'failed'
WHERE id = sqlc.arg('id')
  AND status IN ('pending', 'uploaded')
RETURNING
    id,
    project_id,
    parent_id,
    target_file_id,
    user_id,
    created_at,
    expires_at,
    status,
    object_key,
    size,
    file_name,
    completed_at;

-- name: CreateBlob :one
INSERT INTO blob (
    owner_id,
    object_key,
    size,
    hash
)
VALUES (
    sqlc.arg('owner_id'),
    sqlc.arg('object_key'),
    sqlc.arg('size'),
    sqlc.narg('hash')
)
RETURNING
    id,
    owner_id,
    object_key,
    size,
    hash,
    ref_count,
    created_at;

-- name: GetBlobByID :one
SELECT
    id,
    owner_id,
    object_key,
    size,
    hash,
    ref_count,
    created_at
FROM blob
WHERE id = sqlc.arg('id');

-- name: FindDuplicateBlobByOwnerAndHash :one
SELECT
    id,
    owner_id,
    object_key,
    size,
    hash,
    ref_count,
    created_at
FROM blob
WHERE owner_id = sqlc.arg('owner_id')
  AND hash = sqlc.arg('hash')::TEXT
  AND size = sqlc.arg('size')
  AND ref_count > 0
  AND id <> sqlc.arg('exclude_blob_id')
ORDER BY id ASC
LIMIT 1;

-- name: UpdateBlobHashAndSize :one
UPDATE blob
SET
    hash = sqlc.arg('hash')::TEXT,
    size = sqlc.arg('size')
WHERE id = sqlc.arg('id')
RETURNING
    id,
    owner_id,
    object_key,
    size,
    hash,
    ref_count,
    created_at;

-- name: DeleteBlobByID :exec
DELETE FROM blob
WHERE id = sqlc.arg('id')
  AND ref_count = 0;

-- name: CreateSnapshot :one
INSERT INTO snapshot (
    file_id,
    blob_id,
    version,
    preview_object_key,
    full_text_object_key,
    modified_by
)
VALUES (
    sqlc.arg('file_id'),
    sqlc.arg('blob_id'),
    sqlc.narg('version'),
    sqlc.narg('preview_object_key'),
    sqlc.narg('full_text_object_key'),
    sqlc.narg('modified_by')
)
RETURNING
    id,
    file_id,
    blob_id,
    version,
    preview_object_key,
    full_text_object_key,
    modified_at,
    modified_by;

-- name: GetSnapshotByID :one
SELECT
    s.id,
    s.file_id,
    s.blob_id,
    s.version,
    s.preview_object_key,
    s.full_text_object_key,
    s.modified_at,
    s.modified_by,
    b.owner_id   AS blob_owner_id,
    b.object_key AS blob_object_key,
    b.size       AS blob_size,
    b.hash       AS blob_hash
FROM snapshot s
JOIN blob b ON b.id = s.blob_id
WHERE s.id = sqlc.arg('id');

-- name: GetLatestSnapshotByFileID :one
SELECT
    s.id,
    s.file_id,
    s.blob_id,
    s.version,
    s.preview_object_key,
    s.full_text_object_key,
    s.modified_at,
    s.modified_by,
    b.object_key AS blob_object_key,
    b.size       AS blob_size,
    b.hash       AS blob_hash
FROM snapshot s
JOIN blob b ON b.id = s.blob_id
WHERE s.file_id = sqlc.arg('file_id')
ORDER BY s.version DESC
LIMIT 1;

-- name: ListFileSnapshots :many
SELECT
    s.id,
    s.file_id,
    s.blob_id,
    s.version,
    s.preview_object_key,
    s.full_text_object_key,
    s.modified_at,
    s.modified_by,
    u.username   AS modified_by_username,
    b.object_key AS blob_object_key,
    b.size       AS blob_size,
    b.hash       AS blob_hash
FROM snapshot s
JOIN blob b      ON b.id = s.blob_id
LEFT JOIN app_user u ON u.id = s.modified_by
WHERE s.file_id = sqlc.arg('file_id')
ORDER BY s.version DESC;

-- name: SwitchSnapshotBlob :one
UPDATE snapshot
SET blob_id = sqlc.arg('new_blob_id')
WHERE id = sqlc.arg('snapshot_id')
RETURNING
    id,
    file_id,
    blob_id,
    version,
    preview_object_key,
    full_text_object_key,
    modified_at,
    modified_by;

-- name: UpdateSnapshotArtifacts :one
UPDATE snapshot
SET
    preview_object_key   = COALESCE(sqlc.narg('preview_object_key')::TEXT, preview_object_key),
    full_text_object_key = COALESCE(sqlc.narg('full_text_object_key')::TEXT, full_text_object_key)
WHERE id = sqlc.arg('id')
RETURNING
    id,
    file_id,
    blob_id,
    version,
    preview_object_key,
    full_text_object_key,
    modified_at,
    modified_by;

-- name: DeleteSnapshot :exec
DELETE FROM snapshot
WHERE id = sqlc.arg('id');

-- name: AcquireFileLock :one
SELECT acquire_file_lock(
    sqlc.arg('file_id'),
    sqlc.arg('user_id'),
    sqlc.arg('ttl')::INTERVAL
) AS lock_id;

-- name: GetActiveFileLock :one
SELECT
    fl.id,
    fl.file_id,
    fl.locked_by,
    u.username AS locked_by_username,
    fl.status,
    fl.created_at,
    fl.expires_at
FROM file_lock fl
JOIN app_user u ON u.id = fl.locked_by
WHERE fl.file_id = sqlc.arg('file_id')
  AND fl.status = 'active'
  AND fl.expires_at > now();

-- name: ReleaseFileLockByHolder :one
UPDATE file_lock
SET status = 'released'
WHERE file_id = sqlc.arg('file_id')
  AND locked_by = sqlc.arg('user_id')
  AND status = 'active'
RETURNING
    id,
    file_id,
    locked_by,
    status,
    created_at,
    expires_at;

-- name: ForceReleaseFileLock :one
UPDATE file_lock
SET status = 'released'
WHERE file_id = sqlc.arg('file_id')
  AND status = 'active'
RETURNING
    id,
    file_id,
    locked_by,
    status,
    created_at,
    expires_at;
