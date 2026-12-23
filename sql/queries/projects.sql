-- name: CreateProject :one
INSERT INTO project (
    name,
    description,
    owner_id,
    project_type
)
VALUES (
    sqlc.arg('name'),
    sqlc.narg('description'),
    sqlc.arg('owner_id'),
    COALESCE(sqlc.narg('project_type')::project_type, 'private'::project_type)
)
RETURNING
    id,
    name,
    description,
    owner_id,
    created_at,
    project_type;

-- name: GetProjectByID :one
SELECT
    id,
    name,
    description,
    owner_id,
    created_at,
    project_type
FROM project
WHERE id = sqlc.arg('id');

-- name: GetProjectByOwnerAndName :one
SELECT
    id,
    name,
    description,
    owner_id,
    created_at,
    project_type
FROM project
WHERE owner_id = sqlc.arg('owner_id')
  AND name = sqlc.arg('name');

-- name: UpdateProject :one
UPDATE project
SET
    name         = COALESCE(sqlc.narg('name')::TEXT, name),
    description  = CASE
                       WHEN sqlc.arg('update_description')::BOOLEAN THEN sqlc.narg('description')::TEXT
                       ELSE description
                   END,
    project_type = COALESCE(sqlc.narg('project_type')::project_type, project_type)
WHERE id = sqlc.arg('id')
RETURNING
    id,
    name,
    description,
    owner_id,
    created_at,
    project_type;

-- name: DeleteProject :exec
DELETE FROM project
WHERE id = sqlc.arg('id');

-- name: ListUserOwnedProjects :many
SELECT
    id,
    name,
    description,
    owner_id,
    created_at,
    project_type
FROM project
WHERE owner_id = sqlc.arg('owner_id')
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListUserMemberProjects :many
SELECT
    p.id,
    p.name,
    p.description,
    p.owner_id,
    p.created_at,
    p.project_type,
    pm.role_type,
    pm.joined_at
FROM project_member pm
JOIN project p ON p.id = pm.project_id
WHERE pm.user_id = sqlc.arg('user_id')
ORDER BY pm.joined_at DESC, p.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: ListPublicProjects :many
SELECT
    p.id,
    p.name,
    p.description,
    p.owner_id,
    u.username AS owner_username,
    p.created_at,
    p.project_type
FROM project p
JOIN app_user u ON u.id = p.owner_id
WHERE p.project_type = 'public'
ORDER BY p.created_at DESC, p.id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: GetEffectiveProjectRole :one
WITH candidates AS (
    SELECT 'admin'::role_type AS role, 4 AS weight
    FROM project p
    WHERE p.id = sqlc.arg('project_id')
      AND p.owner_id = sqlc.arg('user_id')

    UNION ALL

    SELECT
        pm.role_type AS role,
        CASE pm.role_type
            WHEN 'admin'    THEN 4
            WHEN 'redactor' THEN 3
            WHEN 'comment'  THEN 2
            ELSE 1
        END AS weight
    FROM project_member pm
    WHERE pm.project_id = sqlc.arg('project_id')
      AND pm.user_id = sqlc.arg('user_id')

    UNION ALL

    SELECT 'viewer'::role_type AS role, 1 AS weight
    FROM project p
    WHERE p.id = sqlc.arg('project_id')
      AND p.project_type = 'public'
)
SELECT role
FROM candidates
ORDER BY weight DESC
LIMIT 1;

-- name: UpsertProjectMember :one
INSERT INTO project_member (project_id, user_id, role_type)
VALUES (sqlc.arg('project_id'), sqlc.arg('user_id'), sqlc.arg('role_type'))
ON CONFLICT (project_id, user_id)
DO UPDATE SET role_type = EXCLUDED.role_type
RETURNING project_id, user_id, role_type, joined_at;

-- name: GetProjectMember :one
SELECT
    project_id,
    user_id,
    role_type,
    joined_at
FROM project_member
WHERE project_id = sqlc.arg('project_id')
  AND user_id = sqlc.arg('user_id');

-- name: ListProjectMembers :many
SELECT
    pm.project_id,
    pm.user_id,
    u.username,
    u.first_name,
    u.second_name,
    pm.role_type,
    pm.joined_at
FROM project_member pm
JOIN app_user u ON u.id = pm.user_id
WHERE pm.project_id = sqlc.arg('project_id')
ORDER BY pm.joined_at ASC, pm.user_id ASC;

-- name: UpdateProjectMemberRole :one
UPDATE project_member
SET role_type = sqlc.arg('role_type')
WHERE project_id = sqlc.arg('project_id')
  AND user_id = sqlc.arg('user_id')
RETURNING project_id, user_id, role_type, joined_at;

-- name: RemoveProjectMember :exec
DELETE FROM project_member
WHERE project_id = sqlc.arg('project_id')
  AND user_id = sqlc.arg('user_id');

-- name: GetProjectStorageBytes :one
SELECT COALESCE(SUM(b.size), 0)::BIGINT AS total_bytes
FROM (
    SELECT DISTINCT b.id, b.size
    FROM file_node fn
    JOIN snapshot s ON s.file_id = fn.id
    JOIN blob b     ON b.id = s.blob_id
    WHERE fn.project_id = sqlc.arg('project_id')
) b;

-- name: CreateOwnershipTransfer :one
INSERT INTO ownership_transfer (
    project_id,
    from_user_id,
    to_user_id,
    expires_at
)
VALUES (
    sqlc.arg('project_id'),
    sqlc.arg('from_user_id'),
    sqlc.arg('to_user_id'),
    COALESCE(sqlc.narg('expires_at')::TIMESTAMPTZ, now() + INTERVAL '7 days')
)
RETURNING
    id,
    project_id,
    from_user_id,
    to_user_id,
    status,
    created_at,
    expires_at,
    resolved_at;

-- name: GetOwnershipTransferByID :one
SELECT
    id,
    project_id,
    from_user_id,
    to_user_id,
    status,
    created_at,
    expires_at,
    resolved_at
FROM ownership_transfer
WHERE id = sqlc.arg('id');

-- name: ListIncomingOwnershipTransfers :many
SELECT
    ot.id,
    ot.project_id,
    p.name AS project_name,
    ot.from_user_id,
    u.username AS from_username,
    ot.to_user_id,
    ot.status,
    ot.created_at,
    ot.expires_at,
    ot.resolved_at
FROM ownership_transfer ot
JOIN project p  ON p.id = ot.project_id
JOIN app_user u ON u.id = ot.from_user_id
WHERE ot.to_user_id = sqlc.arg('to_user_id')
  AND (sqlc.narg('status')::transfer_status IS NULL OR ot.status = sqlc.narg('status')::transfer_status)
ORDER BY ot.created_at DESC, ot.id DESC;

-- name: ResolveOwnershipTransfer :one
UPDATE ownership_transfer
SET
    status      = sqlc.arg('status'),
    resolved_at = now()
WHERE id = sqlc.arg('id')
  AND status = 'pending'
  AND expires_at > now()
RETURNING
    id,
    project_id,
    from_user_id,
    to_user_id,
    status,
    created_at,
    expires_at,
    resolved_at;

-- name: UpdateProjectOwner :one
UPDATE project
SET owner_id = sqlc.arg('new_owner_id')
WHERE id = sqlc.arg('project_id')
RETURNING
    id,
    name,
    description,
    owner_id,
    created_at,
    project_type;

-- name: TransferProjectExclusiveBlobs :exec
UPDATE blob b
SET owner_id = sqlc.arg('new_owner_id')
WHERE EXISTS (
    SELECT 1
    FROM snapshot s
    JOIN file_node fn ON fn.id = s.file_id
    WHERE s.blob_id = b.id
      AND fn.project_id = sqlc.arg('project_id')
)
AND NOT EXISTS (
    SELECT 1
    FROM snapshot s2
    JOIN file_node fn2 ON fn2.id = s2.file_id
    WHERE s2.blob_id = b.id
      AND fn2.project_id <> sqlc.arg('project_id')
);

-- name: ListProjectSharedBlobs :many
SELECT
    s.id AS snapshot_id,
    b.id AS blob_id,
    b.object_key,
    b.size,
    b.hash
FROM snapshot s
JOIN file_node fn ON fn.id = s.file_id
JOIN blob b       ON b.id = s.blob_id
WHERE fn.project_id = sqlc.arg('project_id')
  AND EXISTS (
      SELECT 1
      FROM snapshot s2
      JOIN file_node fn2 ON fn2.id = s2.file_id
      WHERE s2.blob_id = b.id
        AND fn2.project_id <> sqlc.arg('project_id')
  )
ORDER BY s.id ASC;
