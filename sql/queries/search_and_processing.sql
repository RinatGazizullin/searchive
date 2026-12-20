-- name: UpsertFileContent :one
WITH snap_meta AS (
    SELECT
        fn.name AS file_name,
        COALESCE(
            (SELECT array_agg(ut.tag ORDER BY ut.tag) FROM user_tag ut WHERE ut.node_id = fn.id),
            '{}'::TEXT[]
        ) AS user_tags
    FROM snapshot s
    JOIN file_node fn ON fn.id = s.file_id
    WHERE s.id = sqlc.arg('snapshot_id')
)
INSERT INTO file_content (
    snapshot_id,
    snippet_text,
    auto_tags,
    taken_at,
    camera_model,
    latitude,
    longitude,
    search_vector
)
SELECT
    sqlc.arg('snapshot_id'),
    sqlc.narg('snippet_text'),
    COALESCE(sqlc.arg('auto_tags')::TEXT[], '{}'::TEXT[]),
    sqlc.narg('taken_at'),
    sqlc.narg('camera_model'),
    sqlc.narg('latitude'),
    sqlc.narg('longitude'),
    build_file_search_vector(
        sm.file_name,
        sm.user_tags,
        COALESCE(sqlc.arg('auto_tags')::TEXT[], '{}'::TEXT[]),
        sqlc.narg('camera_model')::TEXT,
        COALESCE(sqlc.narg('full_text')::TEXT, sqlc.narg('snippet_text')::TEXT)
    )
FROM snap_meta sm
ON CONFLICT (snapshot_id) DO UPDATE
SET
    snippet_text  = EXCLUDED.snippet_text,
    auto_tags     = EXCLUDED.auto_tags,
    taken_at      = EXCLUDED.taken_at,
    camera_model  = EXCLUDED.camera_model,
    latitude      = EXCLUDED.latitude,
    longitude     = EXCLUDED.longitude,
    search_vector = EXCLUDED.search_vector
RETURNING
    id,
    snapshot_id,
    snippet_text,
    auto_tags,
    taken_at,
    camera_model,
    latitude,
    longitude,
    created_at;

-- name: RebuildLatestSnapshotSearchVector :exec
WITH latest AS (
    SELECT s.id AS snapshot_id, fn.id AS file_id, fn.name AS file_name
    FROM snapshot s
    JOIN file_node fn ON fn.id = s.file_id
    WHERE s.file_id = sqlc.arg('file_id')
    ORDER BY s.version DESC
    LIMIT 1
),
tags AS (
    SELECT COALESCE(array_agg(ut.tag ORDER BY ut.tag), '{}'::TEXT[]) AS user_tags
    FROM user_tag ut
    WHERE ut.node_id = sqlc.arg('file_id')
)
UPDATE file_content fc
SET search_vector = build_file_search_vector(
    latest.file_name,
    tags.user_tags,
    fc.auto_tags,
    fc.camera_model,
    COALESCE(sqlc.narg('full_text')::TEXT, fc.snippet_text)
)
FROM latest, tags
WHERE fc.snapshot_id = latest.snapshot_id;

-- name: GetFileContentBySnapshotID :one
SELECT
    id,
    snapshot_id,
    snippet_text,
    auto_tags,
    taken_at,
    camera_model,
    latitude,
    longitude,
    created_at
FROM file_content
WHERE snapshot_id = sqlc.arg('snapshot_id');

-- name: SearchAccessibleFiles :many
SELECT
    fn.project_id,
    fn.id               AS file_id,
    fn.name             AS file_name,
    fn.file_kind,
    s.id                AS snapshot_id,
    s.version,
    fc.snippet_text,
    t.rank::REAL        AS rank,
    fc.auto_tags,
    t.user_tags::TEXT[] AS user_tags,
    fc.taken_at
FROM search_accessible_files(
    sqlc.arg('user_id'),
    sqlc.narg('query')::TEXT,
    sqlc.narg('file_kind')::file_kind,
    sqlc.narg('taken_from')::TIMESTAMPTZ,
    sqlc.narg('taken_to')::TIMESTAMPTZ,
    sqlc.narg('tags')::TEXT[],
    sqlc.arg('limit_count')::INT
) AS t(
    project_id,
    file_id,
    file_name,
    file_kind,
    snapshot_id,
    version,
    snippet_text,
    rank,
    auto_tags,
    user_tags,
    taken_at
)
JOIN snapshot s      ON s.id = t.snapshot_id::BIGINT
JOIN file_content fc ON fc.snapshot_id = s.id
JOIN file_node fn    ON fn.id = s.file_id
ORDER BY t.rank::REAL DESC, s.modified_at DESC;

-- name: AcquireNextProcessingJob :one
SELECT
    pj.id                                        AS job_id,
    pj.job_type                                  AS job_type,
    pj.snapshot_id                               AS snapshot_id,
    b.id                                         AS blob_id,
    COALESCE(pj.target_object_key, b.object_key) AS object_key,
    s.file_id                                    AS file_id
FROM acquire_next_processing_job(sqlc.arg('lease_ttl')::INTERVAL) AS t(
    job_id,
    job_type,
    snapshot_id,
    blob_id,
    object_key,
    file_id
)
JOIN processing_job pj ON pj.id = t.job_id::BIGINT
LEFT JOIN snapshot s   ON s.id = pj.snapshot_id
LEFT JOIN blob b       ON b.id = COALESCE(pj.blob_id, s.blob_id);

-- name: GetProcessingJobByID :one
SELECT
    id,
    job_type,
    snapshot_id,
    blob_id,
    target_object_key,
    status,
    attempts,
    max_attempts,
    next_retry_at,
    acquired_at,
    lease_expires_at,
    error_message,
    created_at
FROM processing_job
WHERE id = sqlc.arg('id');

-- name: CompleteProcessingJob :one
UPDATE processing_job
SET
    status           = 'done',
    lease_expires_at = NULL,
    error_message    = NULL
WHERE id = sqlc.arg('id')
  AND status = 'acquired'
RETURNING
    id,
    job_type,
    snapshot_id,
    blob_id,
    target_object_key,
    status,
    attempts,
    max_attempts,
    next_retry_at,
    acquired_at,
    lease_expires_at,
    error_message,
    created_at;

-- name: FailProcessingJob :one
SELECT fail_processing_job(
    sqlc.arg('job_id'),
    sqlc.arg('error_message')
) AS new_status;

-- name: GetLatestProcessingJobBySnapshot :one
SELECT
    id,
    job_type,
    snapshot_id,
    blob_id,
    target_object_key,
    status,
    attempts,
    max_attempts,
    next_retry_at,
    acquired_at,
    lease_expires_at,
    error_message,
    created_at
FROM processing_job
WHERE snapshot_id = sqlc.arg('snapshot_id')::BIGINT
ORDER BY created_at DESC, id DESC
LIMIT 1;

-- name: ListProcessingJobs :many
SELECT
    id,
    job_type,
    snapshot_id,
    blob_id,
    target_object_key,
    status,
    attempts,
    max_attempts,
    next_retry_at,
    acquired_at,
    lease_expires_at,
    error_message,
    created_at
FROM processing_job
WHERE (sqlc.narg('status')::job_status IS NULL OR status = sqlc.narg('status')::job_status)
  AND (sqlc.narg('job_type')::job_type IS NULL OR job_type = sqlc.narg('job_type')::job_type)
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListFailedProcessingJobs :many
SELECT
    id,
    job_type,
    snapshot_id,
    blob_id,
    target_object_key,
    status,
    attempts,
    max_attempts,
    next_retry_at,
    acquired_at,
    lease_expires_at,
    error_message,
    created_at
FROM processing_job
WHERE status = 'failed'
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: RetryProcessingJob :one
UPDATE processing_job
SET
    status           = 'pending',
    attempts         = 0,
    next_retry_at    = now(),
    lease_expires_at = NULL,
    error_message    = NULL
WHERE id = sqlc.arg('id')
  AND status = 'failed'
RETURNING
    id,
    job_type,
    snapshot_id,
    blob_id,
    target_object_key,
    status,
    attempts,
    max_attempts,
    next_retry_at,
    acquired_at,
    lease_expires_at,
    error_message,
    created_at;

-- name: ExpireStaleRecords :one
SELECT
    t.expired_locks::INT       AS expired_locks,
    t.expired_tickets::INT     AS expired_tickets,
    t.expired_invitations::INT AS expired_invitations,
    t.expired_transfers::INT   AS expired_transfers,
    t.reclaimed_jobs::INT      AS reclaimed_jobs
FROM expire_stale_records() AS t(
    expired_locks,
    expired_tickets,
    expired_invitations,
    expired_transfers,
    reclaimed_jobs
);
