-- name: CreateInvitation :one
INSERT INTO invitation (
    project_id,
    node_id,
    inviter_id,
    invitee_id,
    role,
    expires_at
)
VALUES (
    sqlc.arg('project_id'),
    sqlc.narg('node_id'),
    sqlc.narg('inviter_id'),
    sqlc.arg('invitee_id'),
    sqlc.arg('role'),
    COALESCE(sqlc.narg('expires_at')::TIMESTAMPTZ, now() + INTERVAL '7 days')
)
RETURNING
    id,
    project_id,
    node_id,
    inviter_id,
    invitee_id,
    role,
    status,
    created_at,
    expires_at;

-- name: GetInvitationByID :one
SELECT
    id,
    project_id,
    node_id,
    inviter_id,
    invitee_id,
    role,
    status,
    created_at,
    expires_at
FROM invitation
WHERE id = sqlc.arg('id');

-- name: ListIncomingInvitations :many
SELECT
    i.id,
    i.project_id,
    p.name AS project_name,
    i.node_id,
    fn.name AS node_name,
    fn.node_type,
    i.inviter_id,
    u.username AS inviter_username,
    i.invitee_id,
    i.role,
    i.status,
    i.created_at,
    i.expires_at
FROM invitation i
JOIN project p       ON p.id = i.project_id
LEFT JOIN file_node fn ON fn.id = i.node_id
LEFT JOIN app_user u   ON u.id = i.inviter_id
WHERE i.invitee_id = sqlc.arg('invitee_id')
  AND (sqlc.narg('status')::invitation_status IS NULL OR i.status = sqlc.narg('status')::invitation_status)
ORDER BY i.created_at DESC, i.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListProjectInvitations :many
SELECT
    i.id,
    i.project_id,
    i.node_id,
    fn.name AS node_name,
    fn.node_type,
    i.inviter_id,
    i.invitee_id,
    u.username AS invitee_username,
    i.role,
    i.status,
    i.created_at,
    i.expires_at
FROM invitation i
JOIN app_user u        ON u.id = i.invitee_id
LEFT JOIN file_node fn ON fn.id = i.node_id
WHERE i.project_id = sqlc.arg('project_id')
  AND (sqlc.narg('status')::invitation_status IS NULL OR i.status = sqlc.narg('status')::invitation_status)
ORDER BY i.created_at DESC, i.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: UpdateInvitationStatus :one
UPDATE invitation
SET status = sqlc.arg('status')
WHERE id = sqlc.arg('id')
  AND status = 'pending'
  AND expires_at > now()
RETURNING
    id,
    project_id,
    node_id,
    inviter_id,
    invitee_id,
    role,
    status,
    created_at,
    expires_at;

-- name: CreateAccessRequest :one
INSERT INTO access_request (
    project_id,
    node_id,
    requester_id,
    message
)
VALUES (
    sqlc.arg('project_id'),
    sqlc.narg('node_id'),
    sqlc.arg('requester_id'),
    sqlc.narg('message')
)
RETURNING
    id,
    project_id,
    node_id,
    requester_id,
    message,
    status,
    granted_role,
    reviewed_by,
    created_at,
    reviewed_at;

-- name: GetAccessRequestByID :one
SELECT
    id,
    project_id,
    node_id,
    requester_id,
    message,
    status,
    granted_role,
    reviewed_by,
    created_at,
    reviewed_at
FROM access_request
WHERE id = sqlc.arg('id');

-- name: ListProjectAccessRequests :many
SELECT
    ar.id,
    ar.project_id,
    ar.node_id,
    fn.name AS node_name,
    fn.node_type,
    ar.requester_id,
    u.username AS requester_username,
    ar.message,
    ar.status,
    ar.granted_role,
    ar.reviewed_by,
    ar.created_at,
    ar.reviewed_at
FROM access_request ar
JOIN app_user u        ON u.id = ar.requester_id
LEFT JOIN file_node fn ON fn.id = ar.node_id
WHERE ar.project_id = sqlc.arg('project_id')
  AND (sqlc.narg('status')::request_status IS NULL OR ar.status = sqlc.narg('status')::request_status)
ORDER BY ar.created_at DESC, ar.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListRequesterAccessRequests :many
SELECT
    ar.id,
    ar.project_id,
    p.name AS project_name,
    ar.node_id,
    fn.name AS node_name,
    fn.node_type,
    ar.requester_id,
    ar.message,
    ar.status,
    ar.granted_role,
    ar.reviewed_by,
    ar.created_at,
    ar.reviewed_at
FROM access_request ar
JOIN project p         ON p.id = ar.project_id
LEFT JOIN file_node fn ON fn.id = ar.node_id
WHERE ar.requester_id = sqlc.arg('requester_id')
ORDER BY ar.created_at DESC, ar.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ApproveAccessRequest :one
UPDATE access_request
SET
    status       = 'approved',
    granted_role = sqlc.arg('granted_role')::role_type,
    reviewed_by  = sqlc.arg('reviewed_by')::BIGINT,
    reviewed_at  = now()
WHERE id = sqlc.arg('id')
  AND status = 'pending'
RETURNING
    id,
    project_id,
    node_id,
    requester_id,
    message,
    status,
    granted_role,
    reviewed_by,
    created_at,
    reviewed_at;

-- name: DeclineAccessRequest :one
UPDATE access_request
SET
    status       = 'declined',
    granted_role = NULL,
    reviewed_by  = sqlc.arg('reviewed_by')::BIGINT,
    reviewed_at  = now()
WHERE id = sqlc.arg('id')
  AND status = 'pending'
RETURNING
    id,
    project_id,
    node_id,
    requester_id,
    message,
    status,
    granted_role,
    reviewed_by,
    created_at,
    reviewed_at;

-- name: CreateFileComment :one
INSERT INTO file_comment (
    snapshot_id,
    file_id,
    author_id,
    content
)
VALUES (
    sqlc.arg('snapshot_id'),
    sqlc.arg('file_id'),
    sqlc.narg('author_id'),
    sqlc.arg('content')
)
RETURNING
    id,
    snapshot_id,
    file_id,
    author_id,
    content,
    created_at;

-- name: GetFileCommentByID :one
SELECT
    id,
    snapshot_id,
    file_id,
    author_id,
    content,
    created_at
FROM file_comment
WHERE id = sqlc.arg('id');

-- name: ListFileComments :many
SELECT
    fc.id,
    fc.snapshot_id,
    s.version AS snapshot_version,
    fc.file_id,
    fc.author_id,
    u.username AS author_username,
    fc.content,
    fc.created_at
FROM file_comment fc
JOIN snapshot s      ON s.id = fc.snapshot_id
LEFT JOIN app_user u ON u.id = fc.author_id
WHERE fc.file_id = sqlc.arg('file_id')
ORDER BY fc.created_at DESC, fc.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListSnapshotComments :many
SELECT
    fc.id,
    fc.snapshot_id,
    fc.file_id,
    fc.author_id,
    u.username AS author_username,
    fc.content,
    fc.created_at
FROM file_comment fc
LEFT JOIN app_user u ON u.id = fc.author_id
WHERE fc.snapshot_id = sqlc.arg('snapshot_id')
ORDER BY fc.created_at ASC, fc.id ASC;

-- name: UpdateFileComment :one
UPDATE file_comment
SET content = sqlc.arg('content')
WHERE id = sqlc.arg('id')
RETURNING
    id,
    snapshot_id,
    file_id,
    author_id,
    content,
    created_at;

-- name: DeleteFileComment :exec
DELETE FROM file_comment
WHERE id = sqlc.arg('id');
