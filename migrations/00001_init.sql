-- +goose Up

CREATE TYPE theme_type AS ENUM ('system', 'light', 'dark');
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

ALTER TABLE app_user
    ADD CONSTRAINT uq_app_user_settings UNIQUE (settings_id),
    ADD CONSTRAINT chk_app_user_username_non_empty CHECK (length(trim(username)) > 0);

CREATE UNIQUE INDEX uq_app_user_username_lower
    ON app_user (lower(username));

ALTER TABLE user_session
    ADD CONSTRAINT chk_user_session_expires_after_created CHECK (expires_at > created_at),
    ADD CONSTRAINT chk_user_session_last_used_after_created CHECK (last_used_at >= created_at);

ALTER TABLE quota
    ADD CONSTRAINT chk_quota_capacity_positive CHECK (capacity > 0);

CREATE UNIQUE INDEX uq_quota_base_per_user
    ON quota (user_id)
    WHERE expires_at IS NULL;

ALTER TABLE project
    ADD CONSTRAINT uq_project_owner_name UNIQUE (owner_id, name);

ALTER TABLE file_node
    ADD CONSTRAINT chk_file_node_not_self_parent CHECK (parent IS NULL OR parent <> id),
    ADD CONSTRAINT chk_file_node_name_safe CHECK (
        length(trim(name)) > 0
        AND name !~ '[/\\]'
        AND name NOT IN ('.', '..')
    ),
    ADD CONSTRAINT chk_file_node_kind_matches_type CHECK (
        (node_type = 'folder' AND file_kind IS NULL)
        OR (node_type = 'file' AND file_kind IS NOT NULL)
    );

CREATE UNIQUE INDEX uq_file_node_active_name
    ON file_node (project_id, parent, name) NULLS NOT DISTINCT
    WHERE trashed_at IS NULL;

ALTER TABLE user_tag
    ADD CONSTRAINT chk_user_tag_non_empty CHECK (length(trim(tag)) > 0);

ALTER TABLE invitation
    ADD CONSTRAINT chk_invitation_not_self CHECK (inviter_id IS NULL OR inviter_id <> invitee_id),
    ADD CONSTRAINT chk_invitation_expires_after_created CHECK (expires_at > created_at),
    ADD CONSTRAINT chk_invitation_node_role_not_admin CHECK (node_id IS NULL OR role <> 'admin');

CREATE UNIQUE INDEX uq_invitation_pending_per_target
    ON invitation (project_id, node_id, invitee_id) NULLS NOT DISTINCT
    WHERE status = 'pending';

ALTER TABLE access_request
    ADD CONSTRAINT chk_access_request_reviewed_at CHECK ((status = 'pending') = (reviewed_at IS NULL)),
    ADD CONSTRAINT chk_access_request_granted_role CHECK ((status = 'approved') = (granted_role IS NOT NULL));

CREATE UNIQUE INDEX uq_access_request_pending
    ON access_request (project_id, node_id, requester_id) NULLS NOT DISTINCT
    WHERE status = 'pending';

ALTER TABLE ownership_transfer
    ADD CONSTRAINT chk_ownership_transfer_not_self CHECK (from_user_id <> to_user_id),
    ADD CONSTRAINT chk_ownership_transfer_expires_after_created CHECK (expires_at > created_at),
    ADD CONSTRAINT chk_ownership_transfer_resolved_at CHECK ((status = 'pending') = (resolved_at IS NULL));

CREATE UNIQUE INDEX uq_ownership_transfer_pending
    ON ownership_transfer (project_id)
    WHERE status = 'pending';

ALTER TABLE blob
    ADD CONSTRAINT chk_blob_size_non_negative CHECK (size >= 0),
    ADD CONSTRAINT chk_blob_ref_count_non_negative CHECK (ref_count >= 0);

ALTER TABLE snapshot
    ADD CONSTRAINT chk_snapshot_version_positive CHECK (version > 0),
    ADD CONSTRAINT uq_snapshot_file_version UNIQUE (file_id, version);

ALTER TABLE file_lock
    ADD CONSTRAINT chk_file_lock_expires_after_created CHECK (expires_at > created_at);

CREATE UNIQUE INDEX uq_file_lock_active_per_file
    ON file_lock (file_id)
    WHERE status = 'active';

ALTER TABLE file_content
    ADD CONSTRAINT uq_file_content_snapshot UNIQUE (snapshot_id),
    ADD CONSTRAINT chk_file_content_latitude_range CHECK (latitude IS NULL OR (latitude >= -90 AND latitude <= 90)),
    ADD CONSTRAINT chk_file_content_longitude_range CHECK (longitude IS NULL OR (longitude >= -180 AND longitude <= 180));

ALTER TABLE ticket
    ADD CONSTRAINT chk_ticket_size_positive CHECK (size > 0),
    ADD CONSTRAINT chk_ticket_expires_after_created CHECK (expires_at > created_at),
    ADD CONSTRAINT chk_ticket_completed_at CHECK ((status = 'completed') = (completed_at IS NOT NULL));

ALTER TABLE processing_job
    ADD CONSTRAINT chk_processing_job_attempts CHECK (attempts >= 0 AND max_attempts > 0),
    ADD CONSTRAINT chk_processing_job_target CHECK (
        (job_type = 'process_snapshot' AND snapshot_id IS NOT NULL)
        OR (job_type = 'delete_blob' AND target_object_key IS NOT NULL)
    );

CREATE UNIQUE INDEX uq_processing_job_active_snapshot
    ON processing_job (snapshot_id)
    WHERE job_type = 'process_snapshot'
      AND status IN ('pending', 'acquired');

ALTER TABLE abuse_report
    ADD CONSTRAINT chk_abuse_report_closed_decision CHECK ((status = 'closed') = (decision IS NOT NULL)),
    ADD CONSTRAINT chk_abuse_report_dismissed_no_actions CHECK (decision <> 'dismissed' OR cardinality(resolution_actions) = 0),
    ADD CONSTRAINT chk_abuse_report_action_taken_has_actions CHECK (decision <> 'action_taken' OR cardinality(resolution_actions) > 0),
    ADD CONSTRAINT chk_abuse_report_no_warn_and_ban CHECK (NOT (resolution_actions @> ARRAY['author_warned', 'author_banned']::moderation_action[]));

CREATE UNIQUE INDEX uq_abuse_report_open_per_reporter_file
    ON abuse_report (reporter_id, file_id)
    WHERE status IN ('pending', 'reviewing')
      AND reporter_id IS NOT NULL
      AND file_id IS NOT NULL;

CREATE INDEX idx_quota_user
    ON quota (user_id, expires_at)
    INCLUDE (capacity);

CREATE INDEX idx_project_public
    ON project (created_at)
    WHERE project_type = 'public';

CREATE INDEX idx_project_member_user
    ON project_member (user_id, project_id);

CREATE INDEX idx_invitation_invitee
    ON invitation (invitee_id, status, created_at);

CREATE INDEX idx_invitation_pending_expires
    ON invitation (expires_at)
    WHERE status = 'pending';

CREATE INDEX idx_access_request_project
    ON access_request (project_id, status, created_at);

CREATE INDEX idx_access_request_requester
    ON access_request (requester_id, created_at DESC);

CREATE INDEX idx_ownership_transfer_to_user
    ON ownership_transfer (to_user_id, status, created_at);

CREATE INDEX idx_ownership_transfer_pending_expires
    ON ownership_transfer (expires_at)
    WHERE status = 'pending';

CREATE INDEX idx_file_node_parent_fk
    ON file_node (parent)
    WHERE parent IS NOT NULL;

CREATE INDEX idx_file_node_trashed
    ON file_node (project_id, trashed_at)
    WHERE trashed_at IS NOT NULL;

CREATE INDEX idx_roles_in_node_user
    ON roles_in_node (user_id, node_id);

CREATE INDEX idx_user_tag_tag
    ON user_tag (tag, node_id);

CREATE INDEX idx_blob_owner_active
    ON blob (owner_id)
    INCLUDE (size)
    WHERE ref_count > 0;

CREATE INDEX idx_blob_owner_hash
    ON blob (owner_id, hash)
    WHERE hash IS NOT NULL;

CREATE INDEX idx_snapshot_blob
    ON snapshot (blob_id);

CREATE INDEX idx_file_lock_active_expires
    ON file_lock (expires_at)
    WHERE status = 'active';

CREATE INDEX idx_comment_file
    ON file_comment (file_id, created_at);

CREATE INDEX idx_comment_snapshot
    ON file_comment (snapshot_id, created_at);

CREATE INDEX idx_content_search
    ON file_content USING GIN (search_vector);

CREATE INDEX idx_content_auto_tags
    ON file_content USING GIN (auto_tags);

CREATE INDEX idx_content_taken_at
    ON file_content (taken_at)
    WHERE taken_at IS NOT NULL;

CREATE INDEX idx_job_pending
    ON processing_job (next_retry_at)
    WHERE status = 'pending';

CREATE INDEX idx_job_acquired_lease
    ON processing_job (lease_expires_at)
    WHERE status = 'acquired';

CREATE INDEX idx_job_snapshot_created
    ON processing_job (snapshot_id, created_at DESC)
    WHERE snapshot_id IS NOT NULL;

CREATE INDEX idx_job_failed
    ON processing_job (created_at DESC)
    WHERE status = 'failed';

CREATE INDEX idx_ticket_project_active
    ON ticket (project_id, expires_at)
    WHERE status IN ('pending', 'uploaded');

CREATE INDEX idx_ticket_active_expires
    ON ticket (expires_at)
    WHERE status IN ('pending', 'uploaded');

CREATE INDEX idx_report_queue
    ON abuse_report (status, reason, created_at);

CREATE INDEX idx_log_project
    ON activity_log (project_id, created_at);

CREATE INDEX idx_log_file
    ON activity_log (file_id, created_at)
    WHERE file_id IS NOT NULL;

CREATE INDEX idx_log_target_users
    ON activity_log USING GIN (target_user_ids);

CREATE INDEX idx_log_created_brin
    ON activity_log USING BRIN (created_at);

CREATE INDEX idx_user_session_user
    ON user_session (user_id, expires_at)
    WHERE revoked_at IS NULL;

CREATE INDEX idx_log_admin_login
    ON activity_log (created_at DESC)
    WHERE action = 'admin.login';

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION get_user_quota_summary(p_user_id BIGINT)
RETURNS TABLE (
    total_capacity  BIGINT,
    used_bytes      BIGINT,
    reserved_bytes  BIGINT,
    available_bytes BIGINT
)
LANGUAGE plpgsql
STABLE
AS $$
DECLARE
    v_total    BIGINT;
    v_used     BIGINT;
    v_reserved BIGINT;
BEGIN
    SELECT COALESCE(SUM(q.capacity), 0)::BIGINT
    INTO v_total
    FROM quota q
    WHERE q.user_id = p_user_id
      AND (q.expires_at IS NULL OR q.expires_at > now());

    SELECT COALESCE(SUM(b.size), 0)::BIGINT
    INTO v_used
    FROM blob b
    WHERE b.owner_id = p_user_id
      AND b.ref_count > 0;

    SELECT COALESCE(SUM(t.size), 0)::BIGINT
    INTO v_reserved
    FROM ticket t
    JOIN project p ON p.id = t.project_id
    WHERE p.owner_id = p_user_id
      AND t.status IN ('pending', 'uploaded')
      AND t.expires_at > now();

    RETURN QUERY
    SELECT v_total,
           v_used,
           v_reserved,
           GREATEST(0::BIGINT, v_total - v_used - v_reserved);
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION acquire_file_lock(
    p_file_id BIGINT,
    p_user_id BIGINT,
    p_ttl     INTERVAL DEFAULT INTERVAL '2 hours'
)
RETURNS BIGINT
LANGUAGE plpgsql
AS $$
DECLARE
    v_trashed_at TIMESTAMPTZ;
    v_node_type  node_type;
    v_lock_id    BIGINT;
    v_locked_by  BIGINT;
BEGIN
    SELECT trashed_at, node_type
    INTO v_trashed_at, v_node_type
    FROM file_node
    WHERE id = p_file_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'File node % does not exist', p_file_id
            USING ERRCODE = 'P0002';
    END IF;

    IF v_node_type <> 'file'::node_type THEN
        RAISE EXCEPTION 'Cannot lock non-file node % (type: %)', p_file_id, v_node_type
            USING ERRCODE = 'P0001';
    END IF;

    IF v_trashed_at IS NOT NULL THEN
        RAISE EXCEPTION 'Cannot lock trashed file node %', p_file_id
            USING ERRCODE = 'P0001';
    END IF;

    UPDATE file_lock
    SET status = 'expired'
    WHERE file_id = p_file_id
      AND status = 'active'
      AND expires_at <= now();

    SELECT id, locked_by
    INTO v_lock_id, v_locked_by
    FROM file_lock
    WHERE file_id = p_file_id
      AND status = 'active';

    IF FOUND THEN
        IF v_locked_by = p_user_id THEN
            UPDATE file_lock
            SET expires_at = now() + p_ttl
            WHERE id = v_lock_id;
            RETURN v_lock_id;
        ELSE
            RAISE EXCEPTION 'File % is already locked by user %', p_file_id, v_locked_by
                USING ERRCODE = 'P0001';
        END IF;
    END IF;

    INSERT INTO file_lock (file_id, locked_by, status, expires_at)
    VALUES (p_file_id, p_user_id, 'active', now() + p_ttl)
    RETURNING id INTO v_lock_id;

    RETURN v_lock_id;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION acquire_next_processing_job(
    p_lease_ttl INTERVAL DEFAULT INTERVAL '5 minutes'
)
RETURNS TABLE (
    job_id      BIGINT,
    job_type    job_type,
    snapshot_id BIGINT,
    blob_id     BIGINT,
    object_key  TEXT,
    file_id     BIGINT
)
LANGUAGE sql
AS $$
    WITH next_job AS (
        SELECT pj.id
        FROM processing_job pj
        WHERE pj.status = 'pending'
          AND pj.next_retry_at <= now()
        ORDER BY pj.next_retry_at ASC, pj.id ASC
        FOR UPDATE SKIP LOCKED
        LIMIT 1
    ),
    updated AS (
        UPDATE processing_job pj
        SET status           = 'acquired',
            attempts         = pj.attempts + 1,
            acquired_at      = now(),
            lease_expires_at = now() + p_lease_ttl
        FROM next_job
        WHERE pj.id = next_job.id
        RETURNING pj.id, pj.job_type, pj.snapshot_id, pj.blob_id, pj.target_object_key
    )
    SELECT u.id                                  AS job_id,
           u.job_type                            AS job_type,
           u.snapshot_id                         AS snapshot_id,
           COALESCE(u.blob_id, s.blob_id)        AS blob_id,
           COALESCE(u.target_object_key, b.object_key) AS object_key,
           s.file_id                             AS file_id
    FROM updated u
    LEFT JOIN snapshot s ON s.id = u.snapshot_id
    LEFT JOIN blob b     ON b.id = COALESCE(u.blob_id, s.blob_id);
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION fail_processing_job(
    p_job_id BIGINT,
    p_error  TEXT
)
RETURNS job_status
LANGUAGE plpgsql
AS $$
DECLARE
    v_new_status job_status;
BEGIN
    UPDATE processing_job
    SET status = CASE
                     WHEN attempts < max_attempts THEN 'pending'::job_status
                     ELSE 'failed'::job_status
                 END,
        next_retry_at = CASE
                            WHEN attempts < max_attempts
                                THEN now() + (INTERVAL '30 seconds' * power(2, GREATEST(0, attempts - 1)))
                            ELSE next_retry_at
                        END,
        lease_expires_at = NULL,
        error_message = p_error
    WHERE id = p_job_id
    RETURNING status INTO v_new_status;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'Processing job % does not exist', p_job_id
            USING ERRCODE = 'P0002';
    END IF;

    RETURN v_new_status;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION get_file_path(p_file_id BIGINT)
RETURNS TEXT
LANGUAGE sql
STABLE
AS $$
    WITH RECURSIVE tree AS (
        SELECT id, parent, name, 1 AS depth
        FROM file_node
        WHERE id = p_file_id
        UNION ALL
        SELECT fn.id, fn.parent, fn.name, t.depth + 1
        FROM file_node fn
        JOIN tree t ON fn.id = t.parent
        WHERE t.depth < 100
    )
    SELECT '/' || string_agg(name, '/' ORDER BY depth DESC)
    FROM tree;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION build_file_search_vector(
    p_file_name    TEXT,
    p_user_tags    TEXT[],
    p_auto_tags    TEXT[],
    p_camera_model TEXT,
    p_full_text    TEXT
)
RETURNS TSVECTOR
LANGUAGE sql
STABLE
AS $$
    SELECT
        setweight(
            to_tsvector(
                'russian',
                COALESCE(p_file_name, '')
                || ' ' || COALESCE(array_to_string(p_user_tags, ' '), '')
                || ' ' || COALESCE(array_to_string(p_auto_tags, ' '), '')
            )
            || to_tsvector(
                'english',
                COALESCE(p_file_name, '')
                || ' ' || COALESCE(array_to_string(p_user_tags, ' '), '')
                || ' ' || COALESCE(array_to_string(p_auto_tags, ' '), '')
            ),
            'A'
        )
        || setweight(
            to_tsvector('russian', COALESCE(p_camera_model, ''))
            || to_tsvector('english', COALESCE(p_camera_model, '')),
            'B'
        )
        || setweight(
            to_tsvector('russian', COALESCE(p_full_text, ''))
            || to_tsvector('english', COALESCE(p_full_text, '')),
            'C'
        );
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION search_accessible_files(
    p_user_id    BIGINT,
    p_query      TEXT,
    p_file_kind  file_kind DEFAULT NULL,
    p_taken_from TIMESTAMPTZ DEFAULT NULL,
    p_taken_to   TIMESTAMPTZ DEFAULT NULL,
    p_tags       TEXT[] DEFAULT NULL,
    p_limit      INT DEFAULT 20
)
RETURNS TABLE (
    project_id   BIGINT,
    file_id      BIGINT,
    file_name    TEXT,
    file_kind    file_kind,
    snapshot_id  BIGINT,
    version      INT,
    snippet_text TEXT,
    rank         REAL,
    auto_tags    TEXT[],
    user_tags    TEXT[],
    taken_at     TIMESTAMPTZ
)
LANGUAGE sql
STABLE
AS $$
    WITH q AS (
        SELECT
            NULLIF(trim(COALESCE(p_query, '')), '') AS raw_q,
            CASE
                WHEN NULLIF(trim(COALESCE(p_query, '')), '') IS NULL THEN NULL::tsquery
                ELSE plainto_tsquery('russian', trim(p_query)) || plainto_tsquery('english', trim(p_query))
            END AS tsq
    )
    SELECT p.id                                   AS project_id,
           fn.id                                  AS file_id,
           fn.name                                AS file_name,
           fn.file_kind                           AS file_kind,
           s.id                                   AS snapshot_id,
           s.version                              AS version,
           fc.snippet_text                        AS snippet_text,
           CASE
               WHEN q.tsq IS NULL THEN 0::REAL
               ELSE ts_rank(fc.search_vector, q.tsq)
           END                                    AS rank,
           fc.auto_tags                           AS auto_tags,
           COALESCE(ut_agg.tags, '{}'::TEXT[])    AS user_tags,
           fc.taken_at                            AS taken_at
    FROM q
    CROSS JOIN file_content fc
    JOIN snapshot s   ON s.id = fc.snapshot_id
    JOIN file_node fn ON fn.id = s.file_id
    JOIN project p    ON p.id = fn.project_id
    LEFT JOIN LATERAL (
        SELECT array_agg(ut.tag ORDER BY ut.tag) AS tags
        FROM user_tag ut
        WHERE ut.node_id = fn.id
    ) ut_agg ON TRUE
    WHERE fn.node_type = 'file'::node_type
      AND fn.trashed_at IS NULL
      AND NOT EXISTS (
          SELECT 1
          FROM snapshot s2
          WHERE s2.file_id = s.file_id
            AND s2.version > s.version
      )
      AND NOT EXISTS (
          WITH RECURSIVE anc AS (
              SELECT fn.parent AS id, 1 AS depth
              UNION ALL
              SELECT f2.parent, anc.depth + 1
              FROM file_node f2
              JOIN anc ON f2.id = anc.id
              WHERE f2.parent IS NOT NULL
                AND anc.depth < 100
          )
          SELECT 1
          FROM anc
          JOIN file_node f_anc ON f_anc.id = anc.id
          WHERE f_anc.trashed_at IS NOT NULL
      )
      AND (
          p.owner_id = p_user_id
          OR p.project_type = 'public'::project_type
          OR EXISTS (
              SELECT 1
              FROM project_member pm
              WHERE pm.project_id = p.id
                AND pm.user_id = p_user_id
          )
          OR EXISTS (
              WITH RECURSIVE node_anc AS (
                  SELECT fn.id AS id, fn.parent AS parent, 1 AS depth
                  UNION ALL
                  SELECT f2.id, f2.parent, node_anc.depth + 1
                  FROM file_node f2
                  JOIN node_anc ON f2.id = node_anc.parent
                  WHERE node_anc.parent IS NOT NULL
                    AND node_anc.depth < 100
              )
              SELECT 1
              FROM node_anc na
              JOIN roles_in_node rin ON rin.node_id = na.id
              WHERE rin.user_id = p_user_id
          )
      )
      AND (q.tsq IS NULL OR fc.search_vector @@ q.tsq)
      AND (p_file_kind IS NULL OR fn.file_kind = p_file_kind)
      AND (p_taken_from IS NULL OR fc.taken_at >= p_taken_from)
      AND (p_taken_to IS NULL OR fc.taken_at <= p_taken_to)
      AND (
          p_tags IS NULL
          OR cardinality(p_tags) = 0
          OR (fc.auto_tags || COALESCE(ut_agg.tags, '{}'::TEXT[])) @> p_tags
      )
    ORDER BY rank DESC, s.modified_at DESC
    LIMIT p_limit;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION expire_stale_records()
RETURNS TABLE (
    expired_locks       INT,
    expired_tickets     INT,
    expired_invitations INT,
    expired_transfers   INT,
    reclaimed_jobs      INT
)
LANGUAGE plpgsql
AS $$
DECLARE
    v_locks       INT;
    v_tickets     INT;
    v_invitations INT;
    v_transfers   INT;
    v_jobs        INT;
BEGIN
    UPDATE file_lock
    SET status = 'expired'
    WHERE status = 'active'
      AND expires_at <= now();
    GET DIAGNOSTICS v_locks = ROW_COUNT;

    UPDATE ticket
    SET status = 'expired'
    WHERE status IN ('pending', 'uploaded')
      AND expires_at <= now();
    GET DIAGNOSTICS v_tickets = ROW_COUNT;

    UPDATE invitation
    SET status = 'expired'
    WHERE status = 'pending'
      AND expires_at <= now();
    GET DIAGNOSTICS v_invitations = ROW_COUNT;

    UPDATE ownership_transfer
    SET status      = 'expired',
        resolved_at = now()
    WHERE status = 'pending'
      AND expires_at <= now();
    GET DIAGNOSTICS v_transfers = ROW_COUNT;

    UPDATE processing_job
    SET status = CASE
                     WHEN attempts < max_attempts THEN 'pending'::job_status
                     ELSE 'failed'::job_status
                 END,
        next_retry_at = CASE
                            WHEN attempts < max_attempts
                                THEN now() + (INTERVAL '30 seconds' * power(2, GREATEST(0, attempts - 1)))
                            ELSE next_retry_at
                        END,
        lease_expires_at = NULL,
        error_message = COALESCE(error_message, 'Worker lease expired')
    WHERE status = 'acquired'
      AND lease_expires_at IS NOT NULL
      AND lease_expires_at <= now();
    GET DIAGNOSTICS v_jobs = ROW_COUNT;

    RETURN QUERY
    SELECT v_locks, v_tickets, v_invitations, v_transfers, v_jobs;
END;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION get_user_sync_feed(
    p_user_id BIGINT,
    p_since   TIMESTAMPTZ,
    p_limit   INT DEFAULT 200
)
RETURNS TABLE (
    id              BIGINT,
    project_id      BIGINT,
    file_id         BIGINT,
    user_id         BIGINT,
    target_user_ids BIGINT[],
    action          TEXT,
    details         JSONB,
    created_at      TIMESTAMPTZ
)
LANGUAGE sql
STABLE
AS $$
    SELECT al.id,
           al.project_id,
           al.file_id,
           al.user_id,
           al.target_user_ids,
           al.action,
           al.details,
           al.created_at
    FROM activity_log al
    LEFT JOIN project p ON p.id = al.project_id
    WHERE al.created_at > p_since
      AND (
          al.target_user_ids @> ARRAY[p_user_id]
          OR p.owner_id = p_user_id
          OR EXISTS (
              SELECT 1
              FROM project_member pm
              WHERE pm.project_id = al.project_id
                AND pm.user_id = p_user_id
          )
          OR (
              al.file_id IS NOT NULL
              AND EXISTS (
                  SELECT 1
                  FROM roles_in_node rin
                  WHERE rin.node_id = al.file_id
                    AND rin.user_id = p_user_id
              )
          )
      )
    ORDER BY al.created_at ASC, al.id ASC
    LIMIT p_limit;
$$;
-- +goose StatementEnd

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_app_user_init_settings()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_settings_id BIGINT;
BEGIN
    IF NEW.settings_id IS NULL THEN
        INSERT INTO settings (theme)
        VALUES ('system')
        RETURNING id INTO v_settings_id;

        NEW.settings_id := v_settings_id;
    END IF;
    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS app_user_init_settings ON app_user;
CREATE TRIGGER app_user_init_settings
    BEFORE INSERT ON app_user
    FOR EACH ROW
    EXECUTE FUNCTION trg_app_user_init_settings();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_file_node_check_hierarchy()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_parent_project BIGINT;
    v_parent_type    node_type;
    v_has_cycle      BOOLEAN;
BEGIN
    IF TG_OP = 'UPDATE' THEN
        NEW.updated_at := now();

        IF OLD.node_type = 'folder' AND NEW.node_type <> 'folder' THEN
            IF EXISTS (SELECT 1 FROM file_node WHERE parent = NEW.id) THEN
                RAISE EXCEPTION 'Cannot change node % from folder to % while it has children',
                    NEW.id, NEW.node_type
                    USING ERRCODE = 'P0001';
            END IF;
        END IF;
    END IF;

    IF NEW.parent IS NULL THEN
        RETURN NEW;
    END IF;

    SELECT project_id, node_type INTO v_parent_project, v_parent_type
    FROM file_node
    WHERE id = NEW.parent;

    IF v_parent_type IS DISTINCT FROM 'folder'::node_type THEN
        RAISE EXCEPTION 'Parent node % is not a folder', NEW.parent
            USING ERRCODE = 'P0001';
    END IF;

    IF v_parent_project IS DISTINCT FROM NEW.project_id THEN
        RAISE EXCEPTION 'Parent node % belongs to project %, expected project %',
            NEW.parent, v_parent_project, NEW.project_id
            USING ERRCODE = 'P0001';
    END IF;

    IF TG_OP = 'UPDATE' AND NEW.id IS NOT NULL AND NEW.parent IS DISTINCT FROM OLD.parent THEN
        WITH RECURSIVE ancestors AS (
            SELECT id, parent
            FROM file_node
            WHERE id = NEW.parent
            UNION ALL
            SELECT fn.id, fn.parent
            FROM file_node fn
            JOIN ancestors a ON fn.id = a.parent
        )
        SELECT EXISTS (SELECT 1 FROM ancestors WHERE id = NEW.id)
        INTO v_has_cycle;

        IF v_has_cycle THEN
            RAISE EXCEPTION 'Cycle detected in file_node hierarchy for node %', NEW.id
                USING ERRCODE = 'P0001';
        END IF;
    END IF;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS file_node_check_hierarchy ON file_node;
CREATE TRIGGER file_node_check_hierarchy
    BEFORE INSERT OR UPDATE ON file_node
    FOR EACH ROW
    EXECUTE FUNCTION trg_file_node_check_hierarchy();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_snapshot_before_insert()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_node_type  node_type;
    v_trashed_at TIMESTAMPTZ;
BEGIN
    SELECT node_type, trashed_at
    INTO v_node_type, v_trashed_at
    FROM file_node
    WHERE id = NEW.file_id
    FOR UPDATE;

    IF NOT FOUND THEN
        RAISE EXCEPTION 'File node % does not exist', NEW.file_id
            USING ERRCODE = 'P0002';
    END IF;

    IF v_node_type <> 'file'::node_type THEN
        RAISE EXCEPTION 'Cannot create snapshot for non-file node % (type: %)',
            NEW.file_id, v_node_type
            USING ERRCODE = 'P0001';
    END IF;

    IF v_trashed_at IS NOT NULL THEN
        RAISE EXCEPTION 'Cannot create snapshot for trashed file node %', NEW.file_id
            USING ERRCODE = 'P0001';
    END IF;

    IF NEW.version IS NULL THEN
        SELECT COALESCE(MAX(version), 0) + 1
        INTO NEW.version
        FROM snapshot
        WHERE file_id = NEW.file_id;
    END IF;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS snapshot_before_insert ON snapshot;
CREATE TRIGGER snapshot_before_insert
    BEFORE INSERT ON snapshot
    FOR EACH ROW
    EXECUTE FUNCTION trg_snapshot_before_insert();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_snapshot_after_insert()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_project_id BIGINT;
    v_blob_size  BIGINT;
BEGIN
    INSERT INTO processing_job (job_type, snapshot_id, status)
    VALUES ('process_snapshot', NEW.id, 'pending');

    SELECT project_id INTO v_project_id
    FROM file_node
    WHERE id = NEW.file_id;

    SELECT size INTO v_blob_size
    FROM blob
    WHERE id = NEW.blob_id;

    INSERT INTO activity_log (project_id, file_id, user_id, action, details)
    VALUES (
        v_project_id,
        NEW.file_id,
        NEW.modified_by,
        'snapshot.created',
        jsonb_build_object(
            'snapshot_id', NEW.id,
            'blob_id', NEW.blob_id,
            'version', NEW.version,
            'size', v_blob_size
        )
    );

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS snapshot_after_insert ON snapshot;
CREATE TRIGGER snapshot_after_insert
    AFTER INSERT ON snapshot
    FOR EACH ROW
    EXECUTE FUNCTION trg_snapshot_after_insert();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_snapshot_sync_blob_ref()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_project_owner BIGINT;
    v_blob_owner    BIGINT;
    v_ref_count     INT;
    v_object_key    TEXT;
BEGIN
    IF TG_OP = 'INSERT' THEN
        SELECT p.owner_id INTO v_project_owner
        FROM file_node fn
        JOIN project p ON p.id = fn.project_id
        WHERE fn.id = NEW.file_id;

        SELECT owner_id INTO v_blob_owner
        FROM blob
        WHERE id = NEW.blob_id
        FOR UPDATE;

        IF v_blob_owner IS DISTINCT FROM v_project_owner THEN
            RAISE EXCEPTION 'Blob % belongs to owner %, expected project owner %',
                NEW.blob_id, v_blob_owner, v_project_owner
                USING ERRCODE = 'P0001';
        END IF;

        IF EXISTS (
            SELECT 1
            FROM processing_job
            WHERE blob_id = NEW.blob_id
              AND job_type = 'delete_blob'
        ) THEN
            RAISE EXCEPTION 'Cannot reference blob % scheduled for deletion', NEW.blob_id
                USING ERRCODE = 'P0001';
        END IF;

        UPDATE blob
        SET ref_count = ref_count + 1
        WHERE id = NEW.blob_id;

        RETURN NEW;
    END IF;

    IF TG_OP = 'UPDATE' THEN
        IF NEW.blob_id IS DISTINCT FROM OLD.blob_id OR NEW.file_id IS DISTINCT FROM OLD.file_id THEN
            SELECT p.owner_id INTO v_project_owner
            FROM file_node fn
            JOIN project p ON p.id = fn.project_id
            WHERE fn.id = NEW.file_id;

            PERFORM 1
            FROM blob
            WHERE id IN (OLD.blob_id, NEW.blob_id)
            ORDER BY id
            FOR UPDATE;

            SELECT owner_id INTO v_blob_owner
            FROM blob
            WHERE id = NEW.blob_id;

            IF v_blob_owner IS DISTINCT FROM v_project_owner THEN
                RAISE EXCEPTION 'Blob % belongs to owner %, expected project owner %',
                    NEW.blob_id, v_blob_owner, v_project_owner
                    USING ERRCODE = 'P0001';
            END IF;

            IF NEW.blob_id IS DISTINCT FROM OLD.blob_id THEN
                IF EXISTS (
                    SELECT 1
                    FROM processing_job
                    WHERE blob_id = NEW.blob_id
                      AND job_type = 'delete_blob'
                ) THEN
                    RAISE EXCEPTION 'Cannot reference blob % scheduled for deletion', NEW.blob_id
                        USING ERRCODE = 'P0001';
                END IF;

                UPDATE blob
                SET ref_count = ref_count + 1
                WHERE id = NEW.blob_id;

                UPDATE blob
                SET ref_count = GREATEST(0, ref_count - 1)
                WHERE id = OLD.blob_id
                RETURNING ref_count, object_key
                INTO v_ref_count, v_object_key;

                IF FOUND AND v_ref_count = 0 THEN
                    INSERT INTO processing_job (job_type, blob_id, target_object_key, status)
                    VALUES ('delete_blob', OLD.blob_id, v_object_key, 'pending');
                END IF;
            END IF;
        END IF;

        RETURN NEW;
    END IF;

    IF TG_OP = 'DELETE' THEN
        UPDATE blob
        SET ref_count = GREATEST(0, ref_count - 1)
        WHERE id = OLD.blob_id
        RETURNING ref_count, object_key
        INTO v_ref_count, v_object_key;

        IF FOUND AND v_ref_count = 0 THEN
            INSERT INTO processing_job (job_type, blob_id, target_object_key, status)
            VALUES ('delete_blob', OLD.blob_id, v_object_key, 'pending');
        END IF;

        RETURN OLD;
    END IF;

    RETURN NULL;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS snapshot_after_delete ON snapshot;
DROP TRIGGER IF EXISTS snapshot_sync_blob_ref ON snapshot;
CREATE TRIGGER snapshot_sync_blob_ref
    AFTER INSERT OR UPDATE OF blob_id, file_id OR DELETE ON snapshot
    FOR EACH ROW
    EXECUTE FUNCTION trg_snapshot_sync_blob_ref();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_ticket_check_quota()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_owner_id  BIGINT;
    v_total     BIGINT;
    v_used      BIGINT;
    v_reserved  BIGINT;
    v_available BIGINT;
BEGIN
    IF NEW.status IN ('pending', 'uploaded') THEN
        SELECT p.owner_id INTO v_owner_id
        FROM project p
        WHERE p.id = NEW.project_id;

        IF v_owner_id IS NULL THEN
            RAISE EXCEPTION 'Project % does not exist', NEW.project_id
                USING ERRCODE = 'P0002';
        END IF;

        PERFORM 1 FROM app_user WHERE id = v_owner_id FOR UPDATE;

        SELECT COALESCE(SUM(q.capacity), 0)::BIGINT
        INTO v_total
        FROM quota q
        WHERE q.user_id = v_owner_id
          AND (q.expires_at IS NULL OR q.expires_at > now());

        SELECT COALESCE(SUM(b.size), 0)::BIGINT
        INTO v_used
        FROM blob b
        WHERE b.owner_id = v_owner_id
          AND b.ref_count > 0;

        SELECT COALESCE(SUM(t.size), 0)::BIGINT
        INTO v_reserved
        FROM ticket t
        JOIN project p ON p.id = t.project_id
        WHERE p.owner_id = v_owner_id
          AND t.status IN ('pending', 'uploaded')
          AND t.expires_at > now();

        v_available := GREATEST(0::BIGINT, v_total - v_used - v_reserved);

        IF v_available < NEW.size THEN
            RAISE EXCEPTION 'Quota exceeded for project owner %: requested % bytes, available % bytes',
                v_owner_id, NEW.size, v_available
                USING ERRCODE = 'P0001';
        END IF;
    END IF;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS ticket_check_quota ON ticket;
CREATE TRIGGER ticket_check_quota
    BEFORE INSERT ON ticket
    FOR EACH ROW
    EXECUTE FUNCTION trg_ticket_check_quota();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_file_comment_sync_file_id()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_file_id BIGINT;
BEGIN
    SELECT file_id INTO v_file_id
    FROM snapshot
    WHERE id = NEW.snapshot_id;

    IF NEW.file_id IS NULL THEN
        NEW.file_id := v_file_id;
    ELSIF NEW.file_id <> v_file_id THEN
        RAISE EXCEPTION 'file_comment.file_id (%) does not match snapshot.file_id (%)',
            NEW.file_id, v_file_id
            USING ERRCODE = 'P0001';
    END IF;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS file_comment_sync_file_id ON file_comment;
CREATE TRIGGER file_comment_sync_file_id
    BEFORE INSERT OR UPDATE OF snapshot_id, file_id ON file_comment
    FOR EACH ROW
    EXECUTE FUNCTION trg_file_comment_sync_file_id();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_abuse_report_timestamps()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.status = 'closed' AND OLD.status <> 'closed' AND NEW.resolved_at IS NULL THEN
        NEW.resolved_at := now();
    END IF;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS abuse_report_timestamps ON abuse_report;
CREATE TRIGGER abuse_report_timestamps
    BEFORE UPDATE ON abuse_report
    FOR EACH ROW
    EXECUTE FUNCTION trg_abuse_report_timestamps();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_file_node_sync_audit()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF TG_OP = 'INSERT' THEN
        INSERT INTO activity_log (project_id, file_id, user_id, action, details)
        VALUES (
            NEW.project_id,
            NEW.id,
            NEW.created_by,
            'file.created',
            jsonb_build_object(
                'name', NEW.name,
                'node_type', NEW.node_type,
                'file_kind', NEW.file_kind,
                'parent', NEW.parent
            )
        );
        RETURN NEW;
    END IF;

    IF TG_OP = 'UPDATE' THEN
        IF NEW.name IS DISTINCT FROM OLD.name THEN
            INSERT INTO activity_log (project_id, file_id, action, details)
            VALUES (
                NEW.project_id,
                NEW.id,
                'file.renamed',
                jsonb_build_object('old_name', OLD.name, 'new_name', NEW.name)
            );
        END IF;

        IF NEW.parent IS DISTINCT FROM OLD.parent THEN
            INSERT INTO activity_log (project_id, file_id, action, details)
            VALUES (
                NEW.project_id,
                NEW.id,
                'file.moved',
                jsonb_build_object('old_parent', OLD.parent, 'new_parent', NEW.parent, 'name', NEW.name)
            );
        END IF;

        IF OLD.trashed_at IS NULL AND NEW.trashed_at IS NOT NULL THEN
            INSERT INTO activity_log (project_id, file_id, action, details)
            VALUES (
                NEW.project_id,
                NEW.id,
                'file.trashed',
                jsonb_build_object('name', NEW.name, 'trashed_at', NEW.trashed_at)
            );
        ELSIF OLD.trashed_at IS NOT NULL AND NEW.trashed_at IS NULL THEN
            INSERT INTO activity_log (project_id, file_id, action, details)
            VALUES (
                NEW.project_id,
                NEW.id,
                'file.restored',
                jsonb_build_object('name', NEW.name)
            );
        END IF;

        RETURN NEW;
    END IF;

    IF TG_OP = 'DELETE' THEN
        INSERT INTO activity_log (project_id, file_id, action, details)
        VALUES (
            OLD.project_id,
            NULL,
            'file.deleted',
            jsonb_build_object(
                'file_id', OLD.id,
                'name', OLD.name,
                'node_type', OLD.node_type,
                'parent', OLD.parent
            )
        );
        RETURN OLD;
    END IF;

    RETURN NULL;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS file_node_trash_audit ON file_node;
DROP TRIGGER IF EXISTS file_node_sync_audit_iu ON file_node;
CREATE TRIGGER file_node_sync_audit_iu
    AFTER INSERT OR UPDATE ON file_node
    FOR EACH ROW
    EXECUTE FUNCTION trg_file_node_sync_audit();

DROP TRIGGER IF EXISTS file_node_sync_audit_d ON file_node;
CREATE TRIGGER file_node_sync_audit_d
    BEFORE DELETE ON file_node
    FOR EACH ROW
    EXECUTE FUNCTION trg_file_node_sync_audit();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_check_node_belongs_to_project()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_node_project BIGINT;
BEGIN
    IF NEW.node_id IS NOT NULL THEN
        SELECT project_id INTO v_node_project
        FROM file_node
        WHERE id = NEW.node_id;

        IF v_node_project IS DISTINCT FROM NEW.project_id THEN
            RAISE EXCEPTION '%.node_id (%) belongs to project %, expected project %',
                TG_TABLE_NAME, NEW.node_id, v_node_project, NEW.project_id
                USING ERRCODE = 'P0001';
        END IF;
    END IF;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS invitation_check_node_project ON invitation;
CREATE TRIGGER invitation_check_node_project
    BEFORE INSERT OR UPDATE OF project_id, node_id ON invitation
    FOR EACH ROW
    EXECUTE FUNCTION trg_check_node_belongs_to_project();

DROP TRIGGER IF EXISTS access_request_check_node_project ON access_request;
CREATE TRIGGER access_request_check_node_project
    BEFORE INSERT OR UPDATE OF project_id, node_id ON access_request
    FOR EACH ROW
    EXECUTE FUNCTION trg_check_node_belongs_to_project();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_ticket_check_nodes()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_node_project BIGINT;
    v_node_type    node_type;
BEGIN
    IF NEW.parent_id IS NOT NULL THEN
        SELECT project_id, node_type
        INTO v_node_project, v_node_type
        FROM file_node
        WHERE id = NEW.parent_id;

        IF v_node_project IS DISTINCT FROM NEW.project_id THEN
            RAISE EXCEPTION 'Ticket parent_id (%) belongs to project %, expected project %',
                NEW.parent_id, v_node_project, NEW.project_id
                USING ERRCODE = 'P0001';
        END IF;

        IF v_node_type IS DISTINCT FROM 'folder'::node_type THEN
            RAISE EXCEPTION 'Ticket parent_id (%) must be a folder, got %',
                NEW.parent_id, v_node_type
                USING ERRCODE = 'P0001';
        END IF;
    END IF;

    IF NEW.target_file_id IS NOT NULL THEN
        SELECT project_id, node_type
        INTO v_node_project, v_node_type
        FROM file_node
        WHERE id = NEW.target_file_id;

        IF v_node_project IS DISTINCT FROM NEW.project_id THEN
            RAISE EXCEPTION 'Ticket target_file_id (%) belongs to project %, expected project %',
                NEW.target_file_id, v_node_project, NEW.project_id
                USING ERRCODE = 'P0001';
        END IF;

        IF v_node_type IS DISTINCT FROM 'file'::node_type THEN
            RAISE EXCEPTION 'Ticket target_file_id (%) must be a file, got %',
                NEW.target_file_id, v_node_type
                USING ERRCODE = 'P0001';
        END IF;
    END IF;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS ticket_check_nodes ON ticket;
CREATE TRIGGER ticket_check_nodes
    BEFORE INSERT OR UPDATE OF project_id, parent_id, target_file_id ON ticket
    FOR EACH ROW
    EXECUTE FUNCTION trg_ticket_check_nodes();

-- +goose StatementBegin
CREATE OR REPLACE FUNCTION trg_abuse_report_check_refs()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_snap_file    BIGINT;
    v_snap_project BIGINT;
    v_file_project BIGINT;
BEGIN
    IF NEW.snapshot_id IS NOT NULL THEN
        SELECT s.file_id, fn.project_id
        INTO v_snap_file, v_snap_project
        FROM snapshot s
        JOIN file_node fn ON fn.id = s.file_id
        WHERE s.id = NEW.snapshot_id;

        IF NEW.file_id IS NOT NULL AND v_snap_file IS DISTINCT FROM NEW.file_id THEN
            RAISE EXCEPTION 'abuse_report.snapshot_id (%) belongs to file %, expected file %',
                NEW.snapshot_id, v_snap_file, NEW.file_id
                USING ERRCODE = 'P0001';
        END IF;

        IF NEW.project_id IS NOT NULL AND v_snap_project IS DISTINCT FROM NEW.project_id THEN
            RAISE EXCEPTION 'abuse_report.snapshot_id (%) belongs to project %, expected project %',
                NEW.snapshot_id, v_snap_project, NEW.project_id
                USING ERRCODE = 'P0001';
        END IF;
    END IF;

    IF NEW.file_id IS NOT NULL AND NEW.project_id IS NOT NULL THEN
        SELECT project_id INTO v_file_project
        FROM file_node
        WHERE id = NEW.file_id;

        IF v_file_project IS DISTINCT FROM NEW.project_id THEN
            RAISE EXCEPTION 'abuse_report.file_id (%) belongs to project %, expected project %',
                NEW.file_id, v_file_project, NEW.project_id
                USING ERRCODE = 'P0001';
        END IF;
    END IF;

    RETURN NEW;
END;
$$;
-- +goose StatementEnd

DROP TRIGGER IF EXISTS abuse_report_check_refs ON abuse_report;
CREATE TRIGGER abuse_report_check_refs
    BEFORE INSERT OR UPDATE OF project_id, file_id, snapshot_id ON abuse_report
    FOR EACH ROW
    EXECUTE FUNCTION trg_abuse_report_check_refs();

-- +goose Down

DROP FUNCTION IF EXISTS trg_abuse_report_check_refs CASCADE;
DROP FUNCTION IF EXISTS trg_ticket_check_nodes CASCADE;
DROP FUNCTION IF EXISTS trg_check_node_belongs_to_project CASCADE;
DROP FUNCTION IF EXISTS trg_file_node_sync_audit CASCADE;
DROP FUNCTION IF EXISTS trg_abuse_report_timestamps CASCADE;
DROP FUNCTION IF EXISTS trg_file_comment_sync_file_id CASCADE;
DROP FUNCTION IF EXISTS trg_ticket_check_quota CASCADE;
DROP FUNCTION IF EXISTS trg_snapshot_sync_blob_ref CASCADE;
DROP FUNCTION IF EXISTS trg_snapshot_after_insert CASCADE;
DROP FUNCTION IF EXISTS trg_snapshot_before_insert CASCADE;
DROP FUNCTION IF EXISTS trg_file_node_check_hierarchy CASCADE;
DROP FUNCTION IF EXISTS trg_app_user_init_settings CASCADE;
DROP FUNCTION IF EXISTS get_user_sync_feed CASCADE;
DROP FUNCTION IF EXISTS expire_stale_records CASCADE;
DROP FUNCTION IF EXISTS search_accessible_files CASCADE;
DROP FUNCTION IF EXISTS build_file_search_vector CASCADE;
DROP FUNCTION IF EXISTS get_file_path CASCADE;
DROP FUNCTION IF EXISTS fail_processing_job CASCADE;
DROP FUNCTION IF EXISTS acquire_next_processing_job CASCADE;
DROP FUNCTION IF EXISTS acquire_file_lock CASCADE;
DROP FUNCTION IF EXISTS get_user_quota_summary CASCADE;
DROP TABLE IF EXISTS activity_log CASCADE;
DROP TABLE IF EXISTS abuse_report CASCADE;
DROP TABLE IF EXISTS processing_job CASCADE;
DROP TABLE IF EXISTS ticket CASCADE;
DROP TABLE IF EXISTS file_content CASCADE;
DROP TABLE IF EXISTS file_comment CASCADE;
DROP TABLE IF EXISTS file_lock CASCADE;
DROP TABLE IF EXISTS snapshot CASCADE;
DROP TABLE IF EXISTS blob CASCADE;
DROP TABLE IF EXISTS ownership_transfer CASCADE;
DROP TABLE IF EXISTS access_request CASCADE;
DROP TABLE IF EXISTS invitation CASCADE;
DROP TABLE IF EXISTS user_tag CASCADE;
DROP TABLE IF EXISTS roles_in_node CASCADE;
DROP TABLE IF EXISTS file_node CASCADE;
DROP TABLE IF EXISTS project_member CASCADE;
DROP TABLE IF EXISTS project CASCADE;
DROP TABLE IF EXISTS quota CASCADE;
DROP TABLE IF EXISTS user_session CASCADE;
DROP TABLE IF EXISTS app_user CASCADE;
DROP TABLE IF EXISTS settings CASCADE;
DROP TYPE IF EXISTS job_status CASCADE;
DROP TYPE IF EXISTS job_type CASCADE;
DROP TYPE IF EXISTS upload_status CASCADE;
DROP TYPE IF EXISTS moderation_action CASCADE;
DROP TYPE IF EXISTS report_decision CASCADE;
DROP TYPE IF EXISTS abuse_report_status CASCADE;
DROP TYPE IF EXISTS reason_type CASCADE;
DROP TYPE IF EXISTS lock_status CASCADE;
DROP TYPE IF EXISTS file_kind CASCADE;
DROP TYPE IF EXISTS node_type CASCADE;
DROP TYPE IF EXISTS project_type CASCADE;
DROP TYPE IF EXISTS transfer_status CASCADE;
DROP TYPE IF EXISTS request_status CASCADE;
DROP TYPE IF EXISTS invitation_status CASCADE;
DROP TYPE IF EXISTS role_type CASCADE;
DROP TYPE IF EXISTS system_role_type CASCADE;
DROP TYPE IF EXISTS theme_type CASCADE;
