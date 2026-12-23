-- name: CreateUser :one
INSERT INTO app_user (
    username,
    password_hash,
    first_name,
    second_name,
    system_role
)
VALUES (
    sqlc.arg('username'),
    sqlc.arg('password_hash'),
    sqlc.narg('first_name'),
    sqlc.narg('second_name'),
    COALESCE(sqlc.narg('system_role')::system_role_type, 'user'::system_role_type)
)
RETURNING
    id,
    username,
    password_hash,
    created_at,
    first_name,
    second_name,
    system_role,
    is_disabled,
    settings_id,
    notifications_read_at;

-- name: GetUserByID :one
SELECT
    id,
    username,
    password_hash,
    created_at,
    first_name,
    second_name,
    system_role,
    is_disabled,
    settings_id,
    notifications_read_at
FROM app_user
WHERE id = sqlc.arg('id');

-- name: GetUserByUsername :one
SELECT
    id,
    username,
    password_hash,
    created_at,
    first_name,
    second_name,
    system_role,
    is_disabled,
    settings_id,
    notifications_read_at
FROM app_user
WHERE lower(username) = lower(sqlc.arg('username')::TEXT);

-- name: ListUsers :many
SELECT
    id,
    username,
    created_at,
    first_name,
    second_name,
    system_role,
    is_disabled,
    settings_id,
    notifications_read_at
FROM app_user
WHERE (sqlc.narg('system_role')::system_role_type IS NULL OR system_role = sqlc.narg('system_role')::system_role_type)
  AND (sqlc.narg('is_disabled')::BOOLEAN IS NULL OR is_disabled = sqlc.narg('is_disabled')::BOOLEAN)
  AND (
      sqlc.narg('search')::TEXT IS NULL
      OR lower(username) LIKE '%' || lower(sqlc.narg('search')::TEXT) || '%'
      OR lower(COALESCE(first_name, '')) LIKE '%' || lower(sqlc.narg('search')::TEXT) || '%'
      OR lower(COALESCE(second_name, '')) LIKE '%' || lower(sqlc.narg('search')::TEXT) || '%'
      OR lower(trim(COALESCE(first_name, '') || ' ' || COALESCE(second_name, ''))) LIKE '%' || lower(sqlc.narg('search')::TEXT) || '%'
  )
ORDER BY created_at DESC, id DESC
LIMIT sqlc.arg('limit_count')
OFFSET sqlc.arg('offset_count');

-- name: UpdateUserProfile :one
UPDATE app_user
SET
    first_name  = sqlc.narg('first_name'),
    second_name = sqlc.narg('second_name')
WHERE id = sqlc.arg('id')
RETURNING
    id,
    username,
    created_at,
    first_name,
    second_name,
    system_role,
    is_disabled,
    settings_id,
    notifications_read_at;

-- name: UpdateUserPassword :exec
UPDATE app_user
SET password_hash = sqlc.arg('password_hash')
WHERE id = sqlc.arg('id');

-- name: UpdateUserSystemRole :one
UPDATE app_user
SET system_role = sqlc.arg('system_role')
WHERE id = sqlc.arg('id')
RETURNING
    id,
    username,
    created_at,
    first_name,
    second_name,
    system_role,
    is_disabled,
    settings_id,
    notifications_read_at;

-- name: SetUserDisabled :one
UPDATE app_user
SET is_disabled = sqlc.arg('is_disabled')
WHERE id = sqlc.arg('id')
RETURNING
    id,
    username,
    created_at,
    first_name,
    second_name,
    system_role,
    is_disabled,
    settings_id,
    notifications_read_at;

-- name: MarkNotificationsRead :one
UPDATE app_user
SET notifications_read_at = COALESCE(sqlc.narg('read_at')::TIMESTAMPTZ, now())
WHERE id = sqlc.arg('id')
RETURNING notifications_read_at;

-- name: GetUserSettings :one
SELECT
    s.id,
    s.theme,
    s.palette,
    s.created_at
FROM settings s
JOIN app_user u ON u.settings_id = s.id
WHERE u.id = sqlc.arg('user_id');

-- name: UpdateUserSettings :one
UPDATE settings s
SET
    theme   = COALESCE(sqlc.narg('theme')::theme_type, s.theme),
    palette = COALESCE(sqlc.narg('palette')::palette_type, s.palette)
FROM app_user u
WHERE u.settings_id = s.id
  AND u.id = sqlc.arg('user_id')
RETURNING
    s.id,
    s.theme,
    s.palette,
    s.created_at;

-- name: CreateUserSession :one
INSERT INTO user_session (
    user_id,
    token_hash,
    user_agent,
    ip_address,
    expires_at
)
VALUES (
    sqlc.arg('user_id'),
    sqlc.arg('token_hash'),
    sqlc.narg('user_agent'),
    sqlc.narg('ip_address'),
    sqlc.arg('expires_at')
)
RETURNING
    id,
    user_id,
    token_hash,
    user_agent,
    ip_address,
    created_at,
    last_used_at,
    expires_at,
    revoked_at;

-- name: GetActiveSessionByTokenHash :one
SELECT
    s.id,
    s.user_id,
    s.token_hash,
    s.user_agent,
    s.ip_address,
    s.created_at,
    s.last_used_at,
    s.expires_at,
    u.username,
    u.system_role,
    u.is_disabled,
    u.notifications_read_at
FROM user_session s
JOIN app_user u ON u.id = s.user_id
WHERE s.token_hash = sqlc.arg('token_hash')
  AND s.revoked_at IS NULL
  AND s.expires_at > now()
  AND u.is_disabled = FALSE;

-- name: TouchUserSession :exec
UPDATE user_session
SET last_used_at = now()
WHERE id = sqlc.arg('id')
  AND revoked_at IS NULL;

-- name: RevokeUserSession :exec
UPDATE user_session
SET revoked_at = now()
WHERE id = sqlc.arg('id')
  AND revoked_at IS NULL;

-- name: RevokeUserSessionByTokenHash :exec
UPDATE user_session
SET revoked_at = now()
WHERE token_hash = sqlc.arg('token_hash')
  AND revoked_at IS NULL;

-- name: RevokeAllUserSessions :exec
UPDATE user_session
SET revoked_at = now()
WHERE user_id = sqlc.arg('user_id')
  AND revoked_at IS NULL;

-- name: ListActiveUserSessions :many
SELECT
    id,
    user_id,
    user_agent,
    ip_address,
    created_at,
    last_used_at,
    expires_at
FROM user_session
WHERE user_id = sqlc.arg('user_id')
  AND revoked_at IS NULL
  AND expires_at > now()
ORDER BY last_used_at DESC;

-- name: LockUserForQuota :one
SELECT id
FROM app_user
WHERE id = sqlc.arg('id')
FOR UPDATE;

-- name: GetUserQuotaSummary :one
SELECT
    t.total_capacity::BIGINT  AS total_capacity,
    t.used_bytes::BIGINT      AS used_bytes,
    t.reserved_bytes::BIGINT  AS reserved_bytes,
    t.available_bytes::BIGINT AS available_bytes
FROM get_user_quota_summary(sqlc.arg('user_id')) AS t(
    total_capacity,
    used_bytes,
    reserved_bytes,
    available_bytes
);

-- name: ListUserQuotas :many
SELECT
    id,
    user_id,
    capacity,
    expires_at
FROM quota
WHERE user_id = sqlc.arg('user_id')
ORDER BY expires_at NULLS FIRST, id ASC;

-- name: UpsertBaseQuota :one
INSERT INTO quota (user_id, capacity, expires_at)
VALUES (sqlc.arg('user_id'), sqlc.arg('capacity'), NULL)
ON CONFLICT (user_id) WHERE expires_at IS NULL
DO UPDATE SET capacity = EXCLUDED.capacity
RETURNING id, user_id, capacity, expires_at;

-- name: AddTemporaryQuota :one
INSERT INTO quota (user_id, capacity, expires_at)
VALUES (sqlc.arg('user_id'), sqlc.arg('capacity'), sqlc.arg('expires_at'))
RETURNING id, user_id, capacity, expires_at;

-- name: DeleteQuota :exec
DELETE FROM quota
WHERE id = sqlc.arg('id');
