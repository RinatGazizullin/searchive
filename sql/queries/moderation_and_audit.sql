-- name: CreateAbuseReport :one
INSERT INTO abuse_report (
    project_id,
    file_id,
    snapshot_id,
    reporter_id,
    reason
)
VALUES (
    sqlc.narg('project_id'),
    sqlc.narg('file_id'),
    sqlc.narg('snapshot_id'),
    sqlc.narg('reporter_id'),
    sqlc.arg('reason')
)
RETURNING
    id,
    project_id,
    file_id,
    snapshot_id,
    reporter_id,
    reason,
    status,
    moderator_id,
    decision,
    resolution_actions,
    resolution,
    created_at,
    resolved_at;

-- name: GetAbuseReportByID :one
SELECT
    id,
    project_id,
    file_id,
    snapshot_id,
    reporter_id,
    reason,
    status,
    moderator_id,
    decision,
    resolution_actions,
    resolution,
    created_at,
    resolved_at
FROM abuse_report
WHERE id = sqlc.arg('id');

-- name: ListAbuseReportQueue :many
SELECT
    ar.id,
    ar.project_id,
    p.name AS project_name,
    ar.file_id,
    fn.name AS file_name,
    ar.snapshot_id,
    ar.reporter_id,
    rep.username AS reporter_username,
    ar.reason,
    ar.status,
    ar.moderator_id,
    mod_u.username AS moderator_username,
    ar.decision,
    ar.resolution_actions,
    ar.resolution,
    ar.created_at,
    ar.resolved_at
FROM abuse_report ar
LEFT JOIN project p      ON p.id = ar.project_id
LEFT JOIN file_node fn   ON fn.id = ar.file_id
LEFT JOIN app_user rep   ON rep.id = ar.reporter_id
LEFT JOIN app_user mod_u ON mod_u.id = ar.moderator_id
WHERE ar.status = sqlc.arg('status')
  AND (sqlc.narg('reason')::reason_type IS NULL OR ar.reason = sqlc.narg('reason')::reason_type)
ORDER BY ar.created_at ASC, ar.id ASC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ClaimAbuseReport :one
UPDATE abuse_report
SET
    status       = 'reviewing',
    moderator_id = sqlc.arg('moderator_id')::BIGINT
WHERE id = sqlc.arg('id')
  AND status = 'pending'
RETURNING
    id,
    project_id,
    file_id,
    snapshot_id,
    reporter_id,
    reason,
    status,
    moderator_id,
    decision,
    resolution_actions,
    resolution,
    created_at,
    resolved_at;

-- name: ResolveAbuseReport :one
UPDATE abuse_report
SET
    status             = 'closed',
    moderator_id       = sqlc.arg('moderator_id')::BIGINT,
    decision           = sqlc.arg('decision')::report_decision,
    resolution_actions = COALESCE(sqlc.arg('resolution_actions')::moderation_action[], '{}'::moderation_action[]),
    resolution         = sqlc.narg('resolution'),
    resolved_at        = now()
WHERE id = sqlc.arg('id')
  AND status IN ('pending', 'reviewing')
RETURNING
    id,
    project_id,
    file_id,
    snapshot_id,
    reporter_id,
    reason,
    status,
    moderator_id,
    decision,
    resolution_actions,
    resolution,
    created_at,
    resolved_at;

-- name: CreateActivityLog :one
INSERT INTO activity_log (
    project_id,
    file_id,
    user_id,
    target_user_ids,
    action,
    details
)
VALUES (
    sqlc.narg('project_id'),
    sqlc.narg('file_id'),
    sqlc.narg('user_id'),
    COALESCE(sqlc.arg('target_user_ids')::BIGINT[], '{}'::BIGINT[]),
    sqlc.arg('action'),
    sqlc.narg('details')
)
RETURNING
    id,
    project_id,
    file_id,
    user_id,
    target_user_ids,
    action,
    details,
    created_at;

-- name: GetUserSyncFeed :many
SELECT
    al.id,
    al.project_id,
    p.name AS project_name,
    al.file_id,
    fn.name AS file_name,
    fn.node_type AS node_type,
    al.user_id,
    u.username AS actor_username,
    al.target_user_ids,
    al.action,
    al.details,
    al.created_at
FROM get_user_sync_feed(
    sqlc.arg('user_id'),
    sqlc.arg('since'),
    sqlc.arg('limit_count')::INT
) AS t(
    id,
    project_id,
    file_id,
    user_id,
    target_user_ids,
    action,
    details,
    created_at
)
JOIN activity_log al ON al.id = t.id::BIGINT
LEFT JOIN app_user u ON u.id = al.user_id
LEFT JOIN project p ON p.id = al.project_id
LEFT JOIN file_node fn ON fn.id = al.file_id
ORDER BY al.created_at ASC, al.id ASC;

-- name: ListProjectActivity :many
SELECT
    al.id,
    al.project_id,
    p.name AS project_name,
    al.file_id,
    fn.name AS file_name,
    fn.node_type AS node_type,
    al.user_id,
    u.username AS actor_username,
    al.target_user_ids,
    al.action,
    al.details,
    al.created_at
FROM activity_log al
LEFT JOIN app_user u ON u.id = al.user_id
LEFT JOIN project p ON p.id = al.project_id
LEFT JOIN file_node fn ON fn.id = al.file_id
WHERE al.project_id = sqlc.arg('project_id')::BIGINT
ORDER BY al.created_at DESC, al.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListFileActivity :many
SELECT
    al.id,
    al.project_id,
    p.name AS project_name,
    al.file_id,
    fn.name AS file_name,
    fn.node_type AS node_type,
    al.user_id,
    u.username AS actor_username,
    al.target_user_ids,
    al.action,
    al.details,
    al.created_at
FROM activity_log al
LEFT JOIN app_user u ON u.id = al.user_id
LEFT JOIN project p ON p.id = al.project_id
LEFT JOIN file_node fn ON fn.id = al.file_id
WHERE al.file_id = sqlc.arg('file_id')::BIGINT
ORDER BY al.created_at DESC, al.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListUserTargetedNotifications :many
SELECT
    al.id,
    al.project_id,
    p.name AS project_name,
    al.file_id,
    fn.name AS file_name,
    fn.node_type AS node_type,
    al.user_id,
    u.username AS actor_username,
    al.target_user_ids,
    al.action,
    al.details,
    al.created_at
FROM activity_log al
LEFT JOIN app_user u ON u.id = al.user_id
LEFT JOIN project p ON p.id = al.project_id
LEFT JOIN file_node fn ON fn.id = al.file_id
WHERE al.target_user_ids @> ARRAY[sqlc.arg('user_id')::BIGINT]
  AND (sqlc.narg('since')::TIMESTAMPTZ IS NULL OR al.created_at > sqlc.narg('since')::TIMESTAMPTZ)
ORDER BY al.created_at DESC, al.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListGlobalActivity :many
SELECT
    al.id,
    al.project_id,
    p.name AS project_name,
    al.file_id,
    fn.name AS file_name,
    fn.node_type AS node_type,
    al.user_id,
    u.username AS actor_username,
    al.target_user_ids,
    al.action,
    al.details,
    al.created_at
FROM activity_log al
LEFT JOIN app_user u ON u.id = al.user_id
LEFT JOIN project p ON p.id = al.project_id
LEFT JOIN file_node fn ON fn.id = al.file_id
WHERE (sqlc.narg('action')::TEXT IS NULL OR al.action = sqlc.narg('action')::TEXT)
  AND (sqlc.narg('user_id')::BIGINT IS NULL OR al.user_id = sqlc.narg('user_id')::BIGINT)
  AND (sqlc.narg('project_id')::BIGINT IS NULL OR al.project_id = sqlc.narg('project_id')::BIGINT)
  AND (sqlc.narg('from_time')::TIMESTAMPTZ IS NULL OR al.created_at >= sqlc.narg('from_time')::TIMESTAMPTZ)
  AND (sqlc.narg('to_time')::TIMESTAMPTZ IS NULL OR al.created_at <= sqlc.narg('to_time')::TIMESTAMPTZ)
ORDER BY al.created_at DESC, al.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListAdminLoginAudit :many
SELECT
    al.id,
    al.user_id,
    u.username AS actor_username,
    al.details,
    al.created_at
FROM activity_log al
LEFT JOIN app_user u ON u.id = al.user_id
WHERE al.action = 'admin.login'
ORDER BY al.created_at DESC, al.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');
