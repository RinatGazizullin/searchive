-- name: CreateFileNode :one
INSERT INTO file_node (
    project_id,
    name,
    node_type,
    file_kind,
    mime_type,
    created_by,
    parent
)
VALUES (
    sqlc.arg('project_id'),
    sqlc.arg('name'),
    sqlc.arg('node_type'),
    sqlc.narg('file_kind'),
    sqlc.narg('mime_type'),
    sqlc.narg('created_by'),
    sqlc.narg('parent')
)
RETURNING
    id,
    project_id,
    name,
    node_type,
    file_kind,
    mime_type,
    created_by,
    created_at,
    updated_at,
    trashed_at,
    parent;

-- name: GetFileNodeByID :one
SELECT
    id,
    project_id,
    name,
    node_type,
    file_kind,
    mime_type,
    created_by,
    created_at,
    updated_at,
    trashed_at,
    parent
FROM file_node
WHERE id = sqlc.arg('id');

-- name: GetFilePath :one
SELECT COALESCE(get_file_path(sqlc.arg('file_id')), '')::TEXT AS path;

-- name: ListFolderChildren :many
SELECT
    id,
    project_id,
    name,
    node_type,
    file_kind,
    mime_type,
    created_by,
    created_at,
    updated_at,
    trashed_at,
    parent
FROM file_node
WHERE project_id = sqlc.arg('project_id')
  AND parent IS NOT DISTINCT FROM sqlc.narg('parent')::BIGINT
  AND trashed_at IS NULL
ORDER BY
    (node_type = 'folder') DESC,
    name ASC;

-- name: ListTrashedNodes :many
SELECT
    id,
    project_id,
    name,
    node_type,
    file_kind,
    mime_type,
    created_by,
    created_at,
    updated_at,
    trashed_at,
    parent
FROM file_node
WHERE project_id = sqlc.arg('project_id')
  AND trashed_at IS NOT NULL
ORDER BY trashed_at DESC, id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: RenameFileNode :one
UPDATE file_node
SET name = sqlc.arg('name')
WHERE id = sqlc.arg('id')
  AND trashed_at IS NULL
RETURNING
    id,
    project_id,
    name,
    node_type,
    file_kind,
    mime_type,
    created_by,
    created_at,
    updated_at,
    trashed_at,
    parent;

-- name: MoveFileNode :one
UPDATE file_node
SET parent = sqlc.narg('parent')
WHERE id = sqlc.arg('id')
  AND trashed_at IS NULL
RETURNING
    id,
    project_id,
    name,
    node_type,
    file_kind,
    mime_type,
    created_by,
    created_at,
    updated_at,
    trashed_at,
    parent;

-- name: TrashFileNode :one
UPDATE file_node
SET trashed_at = now()
WHERE id = sqlc.arg('id')
  AND trashed_at IS NULL
RETURNING
    id,
    project_id,
    name,
    node_type,
    file_kind,
    mime_type,
    created_by,
    created_at,
    updated_at,
    trashed_at,
    parent;

-- name: RestoreFileNode :one
UPDATE file_node
SET trashed_at = NULL
WHERE id = sqlc.arg('id')
  AND trashed_at IS NOT NULL
RETURNING
    id,
    project_id,
    name,
    node_type,
    file_kind,
    mime_type,
    created_by,
    created_at,
    updated_at,
    trashed_at,
    parent;

-- name: DeleteFileNode :exec
DELETE FROM file_node
WHERE id = sqlc.arg('id');

-- name: PurgeExpiredTrashedNodes :many
DELETE FROM file_node
WHERE trashed_at IS NOT NULL
  AND trashed_at <= sqlc.arg('before_time')
RETURNING id, project_id, name;

-- name: HasTrashedAncestor :one
WITH RECURSIVE anc AS (
    SELECT fn.parent AS id, 1 AS depth
    FROM file_node fn
    WHERE fn.id = sqlc.arg('node_id')
    UNION ALL
    SELECT f2.parent, anc.depth + 1
    FROM file_node f2
    JOIN anc ON f2.id = anc.id
    WHERE f2.parent IS NOT NULL
      AND anc.depth < 100
)
SELECT EXISTS (
    SELECT 1
    FROM anc
    JOIN file_node f_anc ON f_anc.id = anc.id
    WHERE f_anc.trashed_at IS NOT NULL
)::BOOLEAN AS has_trashed_ancestor;

-- name: GetEffectiveNodeRole :one
WITH RECURSIVE node_anc AS (
    SELECT fn.id, fn.project_id, fn.parent, 1 AS depth
    FROM file_node fn
    WHERE fn.id = sqlc.arg('node_id')
    UNION ALL
    SELECT f2.id, f2.project_id, f2.parent, na.depth + 1
    FROM file_node f2
    JOIN node_anc na ON f2.id = na.parent
    WHERE na.parent IS NOT NULL
      AND na.depth < 100
),
candidates AS (
    SELECT 'admin'::role_type AS role, 4 AS weight
    FROM node_anc na
    JOIN project p ON p.id = na.project_id
    WHERE na.depth = 1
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
    FROM node_anc na
    JOIN project_member pm ON pm.project_id = na.project_id
    WHERE na.depth = 1
      AND pm.user_id = sqlc.arg('user_id')

    UNION ALL

    SELECT
        rin.role_type AS role,
        CASE rin.role_type
            WHEN 'admin'    THEN 4
            WHEN 'redactor' THEN 3
            WHEN 'comment'  THEN 2
            ELSE 1
        END AS weight
    FROM node_anc na
    JOIN roles_in_node rin ON rin.node_id = na.id
    WHERE rin.user_id = sqlc.arg('user_id')

    UNION ALL

    SELECT 'viewer'::role_type AS role, 1 AS weight
    FROM node_anc na
    JOIN project p ON p.id = na.project_id
    WHERE na.depth = 1
      AND p.project_type = 'public'
)
SELECT role
FROM candidates
ORDER BY weight DESC
LIMIT 1;

-- name: UpsertNodeRole :one
INSERT INTO roles_in_node (node_id, user_id, role_type)
VALUES (sqlc.arg('node_id'), sqlc.arg('user_id'), sqlc.arg('role_type'))
ON CONFLICT (node_id, user_id)
DO UPDATE SET role_type = EXCLUDED.role_type
RETURNING node_id, user_id, role_type, joined_at;

-- name: GetNodeRole :one
SELECT
    node_id,
    user_id,
    role_type,
    joined_at
FROM roles_in_node
WHERE node_id = sqlc.arg('node_id')
  AND user_id = sqlc.arg('user_id');

-- name: ListNodeRoles :many
SELECT
    rin.node_id,
    rin.user_id,
    u.username,
    u.first_name,
    u.second_name,
    rin.role_type,
    rin.joined_at
FROM roles_in_node rin
JOIN app_user u ON u.id = rin.user_id
WHERE rin.node_id = sqlc.arg('node_id')
ORDER BY rin.joined_at ASC, rin.user_id ASC;

-- name: ListUserNodeRoles :many
WITH RECURSIVE user_nodes AS (
    SELECT
        rin.node_id,
        fn.project_id,
        fn.parent,
        fn.name AS node_name,
        fn.node_type,
        fn.file_kind,
        rin.role_type,
        rin.joined_at
    FROM roles_in_node rin
    JOIN file_node fn ON fn.id = rin.node_id
    WHERE rin.user_id = sqlc.arg('user_id')
      AND fn.trashed_at IS NULL
),
anc AS (
    SELECT un.node_id AS root_id, un.parent AS ancestor_id, 1 AS depth
    FROM user_nodes un
    WHERE un.parent IS NOT NULL
    UNION ALL
    SELECT a.root_id, f2.parent AS ancestor_id, a.depth + 1
    FROM file_node f2
    JOIN anc a ON f2.id = a.ancestor_id
    WHERE f2.parent IS NOT NULL
      AND a.depth < 100
)
SELECT
    un.node_id,
    un.project_id,
    p.name AS project_name,
    u.username AS owner_username,
    un.node_name,
    un.node_type,
    un.file_kind,
    un.role_type,
    un.joined_at
FROM user_nodes un
JOIN project p  ON p.id = un.project_id
JOIN app_user u ON u.id = p.owner_id
WHERE NOT EXISTS (
    SELECT 1
    FROM anc a
    JOIN file_node f_anc ON f_anc.id = a.ancestor_id
    WHERE a.root_id = un.node_id
      AND f_anc.trashed_at IS NOT NULL
)
ORDER BY un.joined_at DESC, un.node_id DESC;

-- name: DeleteNodeRole :exec
DELETE FROM roles_in_node
WHERE node_id = sqlc.arg('node_id')
  AND user_id = sqlc.arg('user_id');

-- name: AddUserTag :one
INSERT INTO user_tag (node_id, tag, created_by)
VALUES (sqlc.arg('node_id'), trim(sqlc.arg('tag')::TEXT), sqlc.narg('created_by'))
ON CONFLICT (node_id, tag) DO UPDATE SET node_id = user_tag.node_id
RETURNING node_id, tag, created_by, created_at;

-- name: RemoveUserTag :exec
DELETE FROM user_tag
WHERE node_id = sqlc.arg('node_id')
  AND tag = sqlc.arg('tag');

-- name: ListNodeUserTags :many
SELECT
    node_id,
    tag,
    created_by,
    created_at
FROM user_tag
WHERE node_id = sqlc.arg('node_id')
ORDER BY tag ASC;

-- name: ListNodesByUserTag :many
SELECT
    ut.node_id,
    fn.project_id,
    fn.name,
    fn.node_type,
    fn.file_kind,
    ut.tag,
    ut.created_at
FROM user_tag ut
JOIN file_node fn ON fn.id = ut.node_id
WHERE ut.tag = sqlc.arg('tag')
  AND fn.trashed_at IS NULL
ORDER BY ut.node_id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');
