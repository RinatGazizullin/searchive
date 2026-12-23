CREATE TYPE theme_type AS ENUM ('system', 'light', 'dark');
CREATE TYPE palette_type AS ENUM ('sapphire', 'indigo', 'amethyst', 'teal', 'emerald', 'terracotta', 'graphite');
CREATE TYPE system_role_type AS ENUM ('user', 'admin', 'moderator');
CREATE TYPE role_type AS ENUM ('viewer', 'comment', 'redactor', 'admin');
CREATE TYPE invitation_status AS ENUM ('pending', 'accepted', 'declined', 'revoked', 'expired');
CREATE TYPE request_status AS ENUM ('pending', 'approved', 'declined');
CREATE TYPE transfer_status AS ENUM ('pending', 'accepted', 'declined', 'revoked', 'expired');
CREATE TYPE project_type AS ENUM ('private', 'public');
CREATE TYPE node_type AS ENUM ('folder', 'file');
CREATE TYPE file_kind AS ENUM ('document', 'image', 'other');
CREATE TYPE lock_status AS ENUM ('active', 'released', 'expired');
CREATE TYPE reason_type AS ENUM ('spam', 'harassment', 'inappropriate', 'illegal', 'violence', 'other');
CREATE TYPE abuse_report_status AS ENUM ('pending', 'reviewing', 'closed');
CREATE TYPE report_decision AS ENUM ('dismissed', 'action_taken');
CREATE TYPE moderation_action AS ENUM ('content_removed', 'content_restored', 'author_warned', 'author_banned', 'reporter_warned');
CREATE TYPE upload_status AS ENUM ('pending', 'uploaded', 'completed', 'failed', 'expired');
CREATE TYPE job_type AS ENUM ('process_snapshot', 'delete_blob');
CREATE TYPE job_status AS ENUM ('pending', 'acquired', 'done', 'failed');

CREATE TABLE settings (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    theme theme_type NOT NULL DEFAULT 'system',
    palette palette_type NOT NULL DEFAULT 'sapphire',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE app_user (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    username TEXT NOT NULL,
    password_hash TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    first_name TEXT,
    second_name TEXT,
    system_role system_role_type NOT NULL DEFAULT 'user',
    is_disabled BOOLEAN NOT NULL DEFAULT FALSE,
    settings_id BIGINT REFERENCES settings (id) ON DELETE SET NULL,
    notifications_read_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE user_session (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    token_hash CHAR(64) NOT NULL UNIQUE,
    user_agent TEXT,
    ip_address INET,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    last_used_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ
);

CREATE TABLE quota (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    user_id BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    capacity BIGINT NOT NULL,
    expires_at TIMESTAMPTZ
);

CREATE TABLE project (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    name TEXT NOT NULL,
    description TEXT,
    owner_id BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    project_type project_type NOT NULL DEFAULT 'private'
);

CREATE TABLE project_member (
    project_id BIGINT NOT NULL REFERENCES project (id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    role_type role_type NOT NULL DEFAULT 'viewer',
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (project_id, user_id)
);

CREATE TABLE file_node (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES project (id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    node_type node_type NOT NULL DEFAULT 'file',
    file_kind file_kind,
    mime_type TEXT,
    created_by BIGINT REFERENCES app_user (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    updated_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    trashed_at TIMESTAMPTZ,
    parent BIGINT REFERENCES file_node (id) ON DELETE CASCADE DEFAULT NULL
);

CREATE TABLE roles_in_node (
    node_id BIGINT NOT NULL REFERENCES file_node (id) ON DELETE CASCADE,
    user_id BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    role_type role_type NOT NULL DEFAULT 'viewer',
    joined_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (node_id, user_id)
);

CREATE TABLE user_tag (
    node_id BIGINT NOT NULL REFERENCES file_node (id) ON DELETE CASCADE,
    tag TEXT NOT NULL,
    created_by BIGINT REFERENCES app_user (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    PRIMARY KEY (node_id, tag)
);

CREATE TABLE invitation (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES project (id) ON DELETE CASCADE,
    node_id BIGINT REFERENCES file_node (id) ON DELETE CASCADE DEFAULT NULL,
    inviter_id BIGINT REFERENCES app_user (id) ON DELETE SET NULL,
    invitee_id BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    role role_type NOT NULL DEFAULT 'viewer',
    status invitation_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (now() + INTERVAL '7 days')
);

CREATE TABLE access_request (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES project (id) ON DELETE CASCADE,
    node_id BIGINT REFERENCES file_node (id) ON DELETE CASCADE DEFAULT NULL,
    requester_id BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    message TEXT,
    status request_status NOT NULL DEFAULT 'pending',
    granted_role role_type,
    reviewed_by BIGINT REFERENCES app_user (id) ON DELETE SET NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    reviewed_at TIMESTAMPTZ
);

CREATE TABLE ownership_transfer (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES project (id) ON DELETE CASCADE,
    from_user_id BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    to_user_id BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    status transfer_status NOT NULL DEFAULT 'pending',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (now() + INTERVAL '7 days'),
    resolved_at TIMESTAMPTZ
);

CREATE TABLE blob (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    owner_id BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    object_key TEXT NOT NULL UNIQUE,
    size BIGINT NOT NULL,
    hash CHAR(64),
    ref_count INT NOT NULL DEFAULT 0,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE snapshot (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    file_id BIGINT NOT NULL REFERENCES file_node (id) ON DELETE CASCADE,
    blob_id BIGINT NOT NULL REFERENCES blob (id) ON DELETE RESTRICT,
    version INT NOT NULL,
    preview_object_key TEXT,
    full_text_object_key TEXT,
    modified_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    modified_by BIGINT REFERENCES app_user (id) ON DELETE SET NULL
);

CREATE TABLE file_lock (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    file_id BIGINT NOT NULL REFERENCES file_node (id) ON DELETE CASCADE,
    locked_by BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    status lock_status NOT NULL DEFAULT 'active',
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL DEFAULT (now() + INTERVAL '2 hours')
);

CREATE TABLE file_comment (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    snapshot_id BIGINT NOT NULL REFERENCES snapshot (id) ON DELETE CASCADE,
    file_id BIGINT NOT NULL REFERENCES file_node (id) ON DELETE CASCADE,
    author_id BIGINT REFERENCES app_user (id) ON DELETE SET NULL,
    content TEXT NOT NULL,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE file_content (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    snapshot_id BIGINT NOT NULL REFERENCES snapshot (id) ON DELETE CASCADE,
    snippet_text TEXT,
    auto_tags TEXT[] NOT NULL DEFAULT '{}',
    taken_at TIMESTAMPTZ,
    camera_model TEXT,
    latitude DOUBLE PRECISION,
    longitude DOUBLE PRECISION,
    search_vector TSVECTOR NOT NULL DEFAULT ''::tsvector,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE ticket (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id BIGINT NOT NULL REFERENCES project (id) ON DELETE CASCADE,
    parent_id BIGINT REFERENCES file_node (id) ON DELETE CASCADE DEFAULT NULL,
    target_file_id BIGINT REFERENCES file_node (id) ON DELETE SET NULL,
    user_id BIGINT NOT NULL REFERENCES app_user (id) ON DELETE CASCADE,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    expires_at TIMESTAMPTZ NOT NULL,
    status upload_status NOT NULL DEFAULT 'pending',
    object_key TEXT NOT NULL UNIQUE,
    size BIGINT NOT NULL,
    file_name TEXT NOT NULL,
    completed_at TIMESTAMPTZ
);

CREATE TABLE processing_job (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    job_type job_type NOT NULL DEFAULT 'process_snapshot',
    snapshot_id BIGINT REFERENCES snapshot (id) ON DELETE CASCADE,
    blob_id BIGINT REFERENCES blob (id) ON DELETE SET NULL,
    target_object_key TEXT,
    status job_status NOT NULL DEFAULT 'pending',
    attempts INT NOT NULL DEFAULT 0,
    max_attempts INT NOT NULL DEFAULT 5,
    next_retry_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    acquired_at TIMESTAMPTZ,
    lease_expires_at TIMESTAMPTZ,
    error_message TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);

CREATE TABLE abuse_report (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id BIGINT REFERENCES project (id) ON DELETE SET NULL,
    file_id BIGINT REFERENCES file_node (id) ON DELETE SET NULL,
    snapshot_id BIGINT REFERENCES snapshot (id) ON DELETE SET NULL,
    reporter_id BIGINT REFERENCES app_user (id) ON DELETE SET NULL,
    reason reason_type NOT NULL DEFAULT 'other',
    status abuse_report_status NOT NULL DEFAULT 'pending',
    moderator_id BIGINT REFERENCES app_user (id) ON DELETE SET NULL DEFAULT NULL,
    decision report_decision,
    resolution_actions moderation_action[] NOT NULL DEFAULT '{}',
    resolution TEXT,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now(),
    resolved_at TIMESTAMPTZ
);

CREATE TABLE activity_log (
    id BIGINT GENERATED ALWAYS AS IDENTITY PRIMARY KEY,
    project_id BIGINT REFERENCES project (id) ON DELETE SET NULL,
    file_id BIGINT REFERENCES file_node (id) ON DELETE SET NULL,
    user_id BIGINT REFERENCES app_user (id) ON DELETE SET NULL,
    target_user_ids BIGINT[] NOT NULL DEFAULT '{}',
    action TEXT NOT NULL,
    details JSONB,
    created_at TIMESTAMPTZ NOT NULL DEFAULT now()
);
