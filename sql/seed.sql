BEGIN;

ALTER TABLE app_user           DISABLE TRIGGER USER;
ALTER TABLE file_node          DISABLE TRIGGER USER;
ALTER TABLE snapshot           DISABLE TRIGGER USER;
ALTER TABLE ticket             DISABLE TRIGGER USER;
ALTER TABLE file_comment       DISABLE TRIGGER USER;
ALTER TABLE abuse_report       DISABLE TRIGGER USER;
ALTER TABLE invitation         DISABLE TRIGGER USER;
ALTER TABLE access_request     DISABLE TRIGGER USER;

INSERT INTO settings (theme, created_at)
SELECT
    (ARRAY['system', 'light', 'dark'])[1 + (g % 3)]::theme_type,
    now() - ((2000 - g) * INTERVAL '1 hour')
FROM generate_series(1, 2000) AS g;

INSERT INTO app_user (
    username, password_hash, created_at, first_name, second_name,
    system_role, is_disabled, settings_id, notifications_read_at
)
SELECT
    'user_' || g,
    md5('pass_' || g) || md5('salt_' || g),
    now() - ((2000 - g) * INTERVAL '1 hour'),
    'First' || g,
    'Second' || g,
    CASE
        WHEN g <= 20 THEN 'admin'::system_role_type
        WHEN g <= 50 THEN 'moderator'::system_role_type
        ELSE 'user'::system_role_type
    END,
    (g % 100 = 0),
    g,
    now() - INTERVAL '1 day'
FROM generate_series(1, 2000) AS g;

INSERT INTO user_session (user_id, token_hash, user_agent, ip_address, created_at, last_used_at, expires_at, revoked_at)
SELECT
    g,
    md5('session_tok_' || g) || md5('session_salt_' || g),
    (ARRAY[
        'Mozilla/5.0 (X11; Linux x86_64) Chrome/131.0',
        'Mozilla/5.0 (Macintosh; Intel Mac OS X 14_7) Safari/18.0',
        'Mozilla/5.0 (Windows NT 10.0; Win64; x64) Firefox/133.0'
    ])[1 + (g % 3)],
    ('10.0.' || ((g / 256) % 256) || '.' || (g % 256))::INET,
    now() - INTERVAL '2 days',
    now() - ((g % 36) * INTERVAL '1 hour'),
    now() + INTERVAL '28 days',
    CASE WHEN g % 20 = 0 THEN now() - INTERVAL '1 hour' ELSE NULL END
FROM generate_series(1, 2000) AS g;

INSERT INTO quota (user_id, capacity, expires_at)
SELECT
    g,
    107374182400::BIGINT,
    NULL
FROM generate_series(1, 2000) AS g;

INSERT INTO quota (user_id, capacity, expires_at)
SELECT
    1 + ((g * 7) % 2000),
    53687091200::BIGINT,
    CASE WHEN g % 3 = 0 THEN now() - INTERVAL '10 days' ELSE now() + INTERVAL '90 days' END
FROM generate_series(1, 500) AS g;

INSERT INTO project (name, description, owner_id, created_at, project_type)
SELECT
    'project_' || g,
    'Description for project ' || g,
    1 + ((g - 1) % 2000),
    now() - ((5000 - g) * INTERVAL '30 minutes'),
    CASE WHEN g % 20 < 3 THEN 'public'::project_type ELSE 'private'::project_type END
FROM generate_series(1, 5000) AS g;

INSERT INTO project_member (project_id, user_id, role_type, joined_at)
SELECT
    1 + ((g - 1) % 5000),
    1 + (((g - 1) + 1 + (g / 5000) * 3) % 2000),
    (ARRAY['viewer', 'comment', 'redactor', 'admin'])[1 + (g % 4)]::role_type,
    now() - ((15000 - g) * INTERVAL '4 minutes')
FROM generate_series(1, 15000) AS g
ON CONFLICT (project_id, user_id) DO NOTHING;

INSERT INTO file_node (
    project_id, name, node_type, file_kind, mime_type,
    created_by, created_at, updated_at, trashed_at, parent
)
SELECT
    1 + ((g - 1) % 5000),
    'folder_' || g,
    'folder'::node_type,
    NULL,
    NULL,
    1 + (((g - 1) % 5000) % 2000),
    now() - ((100000 - g) * INTERVAL '2 minutes'),
    now() - ((100000 - g) * INTERVAL '2 minutes'),
    NULL,
    NULL
FROM generate_series(1, 10000) AS g;

INSERT INTO file_node (
    project_id, name, node_type, file_kind, mime_type,
    created_by, created_at, updated_at, trashed_at, parent
)
SELECT
    1 + (((g - 1) % 10000) % 5000),
    'file_' || g || (ARRAY['.pdf', '.docx', '.md', '.jpg', '.png', '.csv'])[1 + (g % 6)],
    'file'::node_type,
    CASE (g % 6)
        WHEN 0 THEN 'document'::file_kind
        WHEN 1 THEN 'document'::file_kind
        WHEN 2 THEN 'document'::file_kind
        WHEN 3 THEN 'image'::file_kind
        WHEN 4 THEN 'image'::file_kind
        ELSE 'other'::file_kind
    END,
    (ARRAY[
        'application/pdf',
        'application/vnd.openxmlformats-officedocument.wordprocessingml.document',
        'text/markdown',
        'image/jpeg',
        'image/png',
        'text/csv'
    ])[1 + (g % 6)],
    1 + ((((g - 1) % 10000) % 5000) % 2000),
    now() - ((90000 - g) * INTERVAL '2 minutes'),
    now() - ((90000 - g) * INTERVAL '2 minutes'),
    CASE WHEN g % 20 = 0 THEN now() - ((g % 30) * INTERVAL '1 day') ELSE NULL END,
    1 + ((g - 1) % 10000)
FROM generate_series(1, 90000) AS g;

INSERT INTO roles_in_node (node_id, user_id, role_type, joined_at)
SELECT
    1 + ((g - 1) % 10000),
    1 + (((g - 1) + (g / 10000) * 7) % 2000),
    (ARRAY['viewer', 'comment', 'redactor'])[1 + (g % 3)]::role_type,
    now() - ((25000 - g) * INTERVAL '3 minutes')
FROM generate_series(1, 25000) AS g
ON CONFLICT (node_id, user_id) DO NOTHING;

INSERT INTO user_tag (node_id, tag, created_by, created_at)
SELECT
    10001 + ((g - 1) % 90000),
    (ARRAY['audit', 'finance', '2026', 'urgent', 'legal', 'contract', 'draft', 'archive'])[1 + (g % 8)],
    1 + (g % 2000),
    now() - ((30000 - g) * INTERVAL '2 minutes')
FROM generate_series(1, 30000) AS g
ON CONFLICT (node_id, tag) DO NOTHING;

INSERT INTO invitation (
    project_id, node_id, inviter_id, invitee_id, role, status, created_at, expires_at
)
SELECT
    1 + ((g - 1) % 5000) AS project_id,
    CASE WHEN g % 3 = 0 THEN 1 + ((g - 1) % 5000) ELSE NULL END AS node_id,
    1 + ((g - 1) % 2000) AS inviter_id,
    1 + (((g - 1) + 1 + (g / 5000)) % 2000) AS invitee_id,
    CASE
        WHEN g % 3 = 0 THEN (ARRAY['viewer', 'comment', 'redactor'])[1 + (g % 3)]::role_type
        ELSE (ARRAY['viewer', 'comment', 'redactor', 'admin'])[1 + (g % 4)]::role_type
    END AS role,
    CASE
        WHEN g % 10 = 0 THEN 'pending'::invitation_status
        WHEN g % 10 IN (1, 2, 3) THEN 'accepted'::invitation_status
        WHEN g % 10 IN (4, 5) THEN 'declined'::invitation_status
        WHEN g % 10 IN (6, 7) THEN 'revoked'::invitation_status
        ELSE 'expired'::invitation_status
    END AS status,
    CASE
        WHEN g % 10 = 0 AND g % 50 = 0 THEN now() - INTERVAL '10 days'
        WHEN g % 10 = 0 THEN now() - INTERVAL '1 day'
        ELSE now() - INTERVAL '15 days' - ((25000 - g) * INTERVAL '1 minute')
    END AS created_at,
    CASE
        WHEN g % 10 = 0 AND g % 50 = 0 THEN now() - INTERVAL '3 days'
        WHEN g % 10 = 0 THEN now() + INTERVAL '6 days'
        ELSE now() - INTERVAL '8 days' - ((25000 - g) * INTERVAL '1 minute')
    END AS expires_at
FROM generate_series(1, 25000) AS g
ON CONFLICT DO NOTHING;

INSERT INTO access_request (
    project_id, node_id, requester_id, message, status,
    granted_role, reviewed_by, created_at, reviewed_at
)
SELECT
    1 + ((g - 1) % 5000),
    NULL,
    1 + ((g + 100) % 2000),
    'Please grant access to project #' || (1 + ((g - 1) % 5000)),
    CASE
        WHEN g % 3 = 0 THEN 'pending'::request_status
        WHEN g % 3 = 1 THEN 'approved'::request_status
        ELSE 'declined'::request_status
    END,
    CASE WHEN g % 3 = 1 THEN 'viewer'::role_type ELSE NULL END,
    CASE WHEN g % 3 = 0 THEN NULL ELSE 1 + ((g - 1) % 2000) END,
    now() - ((2000 - g) * INTERVAL '15 minutes'),
    CASE WHEN g % 3 = 0 THEN NULL ELSE now() - ((2000 - g) * INTERVAL '10 minutes') END
FROM generate_series(1, 2000) AS g
ON CONFLICT DO NOTHING;

INSERT INTO ownership_transfer (
    project_id, from_user_id, to_user_id, status,
    created_at, expires_at, resolved_at
)
SELECT
    p.id,
    p.owner_id,
    1 + (p.owner_id % 2000),
    CASE
        WHEN p.id % 5 = 0 THEN 'pending'::transfer_status
        WHEN p.id % 5 = 1 THEN 'accepted'::transfer_status
        WHEN p.id % 5 = 2 THEN 'declined'::transfer_status
        WHEN p.id % 5 = 3 THEN 'revoked'::transfer_status
        ELSE 'expired'::transfer_status
    END,
    now() - INTERVAL '10 days',
    now() - INTERVAL '3 days',
    CASE WHEN p.id % 5 = 0 THEN NULL ELSE now() - INTERVAL '4 days' END
FROM project p
WHERE p.id <= 500;

INSERT INTO blob (owner_id, object_key, size, hash, ref_count, created_at)
SELECT
    p.owner_id,
    's3://searchive/v1/' || fn.id || '.bin',
    1024 + ((fn.id * 137) % 10485760),
    CASE
        WHEN fn.id % 10 = 0 THEN md5('shared_blob_' || (fn.id % 500)) || md5('shared_blob_' || (fn.id % 500))
        ELSE md5('v1_hash_' || fn.id) || md5('v1_salt_' || fn.id)
    END,
    1,
    now() - ((150000 - fn.id) * INTERVAL '1 minute')
FROM file_node fn
JOIN project p ON p.id = fn.project_id
WHERE fn.id BETWEEN 10001 AND 100000
ORDER BY fn.id;

INSERT INTO blob (owner_id, object_key, size, hash, ref_count, created_at)
SELECT
    p.owner_id,
    's3://searchive/v2/' || fn.id || '.bin',
    2048 + ((fn.id * 251) % 10485760),
    md5('v2_hash_' || fn.id) || md5('v2_salt_' || fn.id),
    1,
    now() - ((60000 - (fn.id - 10000)) * INTERVAL '1 minute')
FROM file_node fn
JOIN project p ON p.id = fn.project_id
WHERE fn.id BETWEEN 10001 AND 55000
ORDER BY fn.id;

INSERT INTO snapshot (
    file_id, blob_id, version, preview_object_key, full_text_object_key, modified_at, modified_by
)
SELECT
    10000 + g,
    g,
    1,
    CASE WHEN g % 3 = 0 THEN 's3://searchive/previews/v1_' || g || '.webp' ELSE NULL END,
    's3://searchive/fulltext/v1_' || g || '.txt',
    now() - ((135000 - g) * INTERVAL '1 minute'),
    1 + (g % 2000)
FROM generate_series(1, 90000) AS g;

INSERT INTO snapshot (
    file_id, blob_id, version, preview_object_key, full_text_object_key, modified_at, modified_by
)
SELECT
    10000 + g,
    90000 + g,
    2,
    CASE WHEN g % 3 = 0 THEN 's3://searchive/previews/v2_' || g || '.webp' ELSE NULL END,
    's3://searchive/fulltext/v2_' || g || '.txt',
    now() - ((45000 - g) * INTERVAL '1 minute'),
    1 + ((g + 13) % 2000)
FROM generate_series(1, 45000) AS g;

INSERT INTO file_content (
    snapshot_id, snippet_text, auto_tags, taken_at, camera_model,
    latitude, longitude, search_vector, created_at
)
SELECT
    s.id,
    t.snippet,
    t.tags,
    CASE WHEN fn.file_kind = 'image' THEN now() - ((s.id % 365) * INTERVAL '1 day') ELSE NULL END,
    CASE WHEN fn.file_kind = 'image' THEN (ARRAY['Canon EOS R6', 'Sony A7 IV', 'iPhone 16 Pro'])[1 + (s.id % 3)] ELSE NULL END,
    CASE WHEN fn.file_kind = 'image' THEN 55.75 + ((s.id % 100) * 0.001) ELSE NULL END,
    CASE WHEN fn.file_kind = 'image' THEN 37.61 + ((s.id % 100) * 0.001) ELSE NULL END,
    build_file_search_vector(
        fn.name,
        NULL::TEXT[],
        t.tags,
        CASE WHEN fn.file_kind = 'image' THEN (ARRAY['Canon EOS R6', 'Sony A7 IV', 'iPhone 16 Pro'])[1 + (s.id % 3)] ELSE NULL END,
        t.snippet
    ),
    s.modified_at
FROM snapshot s
JOIN file_node fn ON fn.id = s.file_id
CROSS JOIN LATERAL (
    SELECT
        CASE
            WHEN s.id % 500 = 0 THEN
                'quarterly_audit_2026 confidential financial compliance report postgres indexing benchmark document #' || s.id
            WHEN s.id % 200 = 0 THEN
                'cryptography_whitepaper distributed archive storage architecture specification version #' || s.id
            ELSE
                'standard archive document content project notes meeting summary draft file #' || s.id
                || ' section ' || (ARRAY['alpha', 'beta', 'gamma', 'delta', 'epsilon'])[1 + (s.id % 5)]
        END AS snippet,
        CASE
            WHEN s.id % 500 = 0 THEN ARRAY['audit', 'finance', '2026', 'urgent']
            WHEN s.id % 100 = 0 THEN ARRAY['legal', 'contract', 'verified']
            WHEN s.id % 10 = 0  THEN ARRAY['draft', 'internal']
            ELSE ARRAY['archive', 'general']
        END AS tags
) t;

INSERT INTO processing_job (
    job_type, snapshot_id, blob_id, target_object_key, status,
    attempts, max_attempts, next_retry_at, acquired_at, lease_expires_at,
    error_message, created_at
)
SELECT
    'process_snapshot'::job_type,
    g,
    NULL,
    NULL,
    CASE
        WHEN g > 134700 THEN 'pending'::job_status
        WHEN g > 134250 THEN 'acquired'::job_status
        WHEN g % 100 = 0 THEN 'failed'::job_status
        ELSE 'done'::job_status
    END,
    CASE
        WHEN g > 134700 THEN 0
        WHEN g > 134250 THEN 1
        WHEN g % 100 = 0 THEN 5
        ELSE 1
    END,
    5,
    now() - ((135000 - g) * INTERVAL '10 seconds'),
    CASE WHEN g <= 134700 THEN now() - ((135000 - g) * INTERVAL '30 seconds') ELSE NULL END,
    CASE
        WHEN g > 134500 AND g <= 134700 THEN now() + INTERVAL '5 minutes'
        WHEN g > 134250 AND g <= 134500 THEN now() - INTERVAL '5 minutes'
        ELSE NULL
    END,
    CASE WHEN g % 100 = 0 AND g <= 134250 THEN 'OCR parser timeout' ELSE NULL END,
    now() - ((135000 - g) * INTERVAL '30 seconds')
FROM generate_series(1, 135000) AS g;

INSERT INTO processing_job (
    job_type, snapshot_id, blob_id, target_object_key, status,
    attempts, max_attempts, next_retry_at, created_at
)
SELECT
    'delete_blob'::job_type,
    NULL,
    NULL,
    's3://searchive/orphans/blob_' || g || '.bin',
    'pending'::job_status,
    0,
    5,
    now() - ((100 - g) * INTERVAL '1 minute'),
    now() - ((100 - g) * INTERVAL '1 minute')
FROM generate_series(1, 100) AS g;

INSERT INTO file_lock (file_id, locked_by, status, created_at, expires_at)
SELECT
    10000 + g,
    1 + (g % 2000),
    CASE
        WHEN g <= 2000 THEN 'active'::lock_status
        WHEN g % 2 = 0 THEN 'released'::lock_status
        ELSE 'expired'::lock_status
    END,
    CASE
        WHEN g <= 500  THEN now() - INTERVAL '3 hours'
        WHEN g <= 2000 THEN now() - INTERVAL '15 minutes'
        ELSE now() - INTERVAL '5 hours' - (g * INTERVAL '1 minute')
    END,
    CASE
        WHEN g <= 500  THEN now() - INTERVAL '1 hour'
        WHEN g <= 2000 THEN now() + INTERVAL '1 hour 45 minutes'
        ELSE now() - INTERVAL '3 hours' - (g * INTERVAL '1 minute')
    END
FROM generate_series(1, 40000) AS g;

INSERT INTO file_comment (snapshot_id, file_id, author_id, content, created_at)
SELECT
    1 + ((g - 1) % 90000),
    10001 + ((g - 1) % 90000),
    1 + (g % 2000),
    'Review comment #' || g || ' on snapshot version.',
    now() - ((100000 - g) * INTERVAL '1 minute')
FROM generate_series(1, 100000) AS g;

INSERT INTO ticket (
    project_id, parent_id, target_file_id, user_id, created_at, expires_at,
    status, object_key, size, file_name, completed_at
)
SELECT
    1 + ((g - 1) % 5000),
    NULL,
    10001 + ((g - 1) % 90000),
    1 + ((g - 1) % 2000),
    CASE
        WHEN g > 59000 THEN now() - INTERVAL '5 minutes'
        WHEN g > 55200 THEN now() - INTERVAL '2 hours'
        ELSE now() - INTERVAL '2 days' - ((55200 - g) * INTERVAL '1 minute')
    END,
    CASE
        WHEN g > 59000 THEN now() + INTERVAL '1 hour'
        WHEN g > 55200 THEN now() - INTERVAL '10 minutes'
        ELSE now() - INTERVAL '2 days' - ((55200 - g) * INTERVAL '1 minute') + INTERVAL '1 hour'
    END,
    CASE
        WHEN g > 57600 THEN 'pending'::upload_status
        WHEN g > 55200 THEN 'uploaded'::upload_status
        WHEN g % 10 = 0 THEN 'failed'::upload_status
        WHEN g % 10 = 1 THEN 'expired'::upload_status
        ELSE 'completed'::upload_status
    END,
    'uploads/ticket_' || g || '.bin',
    4096 + ((g * 997) % 52428800),
    'upload_' || g || '.pdf',
    CASE
        WHEN g <= 55200 AND g % 10 NOT IN (0, 1)
            THEN now() - INTERVAL '2 days' - ((55200 - g) * INTERVAL '1 minute') + INTERVAL '5 minutes'
        ELSE NULL
    END
FROM generate_series(1, 60000) AS g;

INSERT INTO abuse_report (
    project_id, file_id, snapshot_id, reporter_id, reason, status, moderator_id,
    decision, resolution_actions, resolution, created_at, resolved_at
)
SELECT
    1 + (((g - 1) % 10000) % 5000),
    10000 + g,
    g,
    51 + ((g - 1) % 1950),
    (ARRAY['spam', 'harassment', 'inappropriate', 'illegal', 'violence', 'other'])[1 + (g % 6)]::reason_type,
    CASE
        WHEN g > 38000 THEN 'pending'::abuse_report_status
        WHEN g > 36000 THEN 'reviewing'::abuse_report_status
        ELSE 'closed'::abuse_report_status
    END,
    CASE
        WHEN g > 38000 THEN NULL
        ELSE 21 + (g % 30)
    END,
    CASE
        WHEN g > 36000 THEN NULL
        WHEN g % 3 = 0 THEN 'dismissed'::report_decision
        ELSE 'action_taken'::report_decision
    END,
    CASE
        WHEN g > 36000 THEN '{}'::moderation_action[]
        WHEN g % 3 = 0 THEN '{}'::moderation_action[]
        WHEN g % 6 = 1 THEN ARRAY['content_removed', 'author_banned']::moderation_action[]
        WHEN g % 6 = 2 THEN ARRAY['content_removed', 'author_warned']::moderation_action[]
        WHEN g % 6 = 4 THEN ARRAY['content_removed']::moderation_action[]
        ELSE ARRAY['reporter_warned']::moderation_action[]
    END,
    CASE WHEN g <= 36000 THEN 'Reviewed by moderator' ELSE NULL END,
    now() - ((40000 - g) * INTERVAL '5 minutes'),
    CASE WHEN g <= 36000 THEN now() - ((40000 - g) * INTERVAL '4 minutes') ELSE NULL END
FROM generate_series(1, 40000) AS g;

INSERT INTO activity_log (project_id, file_id, user_id, target_user_ids, action, details, created_at)
SELECT
    1 + ((g * 17) % 5000),
    10001 + ((g * 31) % 90000),
    1 + ((g * 13) % 2000),
    CASE WHEN g % 5 = 0 THEN ARRAY[1 + ((g * 19) % 2000)]::BIGINT[] ELSE '{}'::BIGINT[] END,
    (ARRAY['file.created', 'snapshot.created', 'file.renamed', 'file.moved', 'file.trashed', 'comment.added'])[1 + (g % 6)],
    jsonb_build_object('seq', g, 'ip', '10.0.' || ((g / 255) % 255) || '.' || (g % 255)),
    now() - ((300000 - g) * INTERVAL '50 seconds')
FROM generate_series(1, 300000) AS g;

INSERT INTO activity_log (project_id, file_id, user_id, target_user_ids, action, details, created_at)
SELECT
    NULL,
    NULL,
    CASE WHEN g % 5 = 0 THEN NULL ELSE 1 + (g % 20) END,
    '{}'::BIGINT[],
    'admin.login',
    jsonb_build_object(
        'username_attempted', CASE WHEN g % 5 = 0 THEN 'unknown_admin_' || g ELSE 'user_' || (1 + (g % 20)) END,
        'ip_address', '192.168.1.' || (1 + (g % 250)),
        'succeeded', (g % 5 <> 0)
    ),
    now() - ((500 - g) * INTERVAL '10 minutes')
FROM generate_series(1, 500) AS g;

ALTER TABLE app_user           ENABLE TRIGGER USER;
ALTER TABLE file_node          ENABLE TRIGGER USER;
ALTER TABLE snapshot           ENABLE TRIGGER USER;
ALTER TABLE ticket             ENABLE TRIGGER USER;
ALTER TABLE file_comment       ENABLE TRIGGER USER;
ALTER TABLE abuse_report       ENABLE TRIGGER USER;
ALTER TABLE invitation         ENABLE TRIGGER USER;
ALTER TABLE access_request     ENABLE TRIGGER USER;

COMMIT;

VACUUM ANALYZE;
