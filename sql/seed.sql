BEGIN;

ALTER TABLE app_user     DISABLE TRIGGER USER;
ALTER TABLE file_node    DISABLE TRIGGER USER;
ALTER TABLE snapshot     DISABLE TRIGGER USER;
ALTER TABLE ticket       DISABLE TRIGGER USER;
ALTER TABLE file_comment DISABLE TRIGGER USER;
ALTER TABLE abuse_report DISABLE TRIGGER USER;

INSERT INTO settings (theme, created_at)
SELECT
    (ARRAY['system', 'light', 'dark'])[1 + (g % 3)]::theme_type,
    now() - ((2000 - g) * INTERVAL '1 hour')
FROM generate_series(1, 2000) AS g;

INSERT INTO app_user (username, password_hash, created_at, first_name, second_name, system_role, is_disabled, settings_id)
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
    g
FROM generate_series(1, 2000) AS g;

INSERT INTO quota (user_id, capacity, expires_at)
SELECT
    g,
    107374182400::BIGINT, -- 100 GiB базовая квота
    NULL
FROM generate_series(1, 2000) AS g;

INSERT INTO quota (user_id, capacity, expires_at)
SELECT
    1 + ((g * 7) % 2000),
    53687091200::BIGINT, -- +50 GiB временный пакет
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

INSERT INTO project_invitation (project_id, inviter_id, invitee_id, role, status, created_at, expires_at)
SELECT
    1 + ((g - 1) % 5000) AS project_id,
    1 + ((g - 1) % 2000) AS inviter_id,
    1 + (((g - 1) + 1 + (g / 5000)) % 2000) AS invitee_id,
    (ARRAY['viewer', 'comment', 'redactor', 'admin'])[1 + (g % 4)]::role_type,
    CASE
        WHEN g % 10 = 0 THEN 'pending'::invitation_status
        WHEN g % 10 IN (1, 2, 3, 4) THEN 'accepted'::invitation_status
        WHEN g % 10 IN (5, 6, 7) THEN 'declined'::invitation_status
        ELSE 'expired'::invitation_status
    END,
    now() - ((25000 - g) * INTERVAL '5 minutes'),
    CASE
        WHEN g % 10 = 0 AND g % 50 = 0 THEN now() - INTERVAL '1 day'
        WHEN g % 10 = 0 THEN now() + INTERVAL '7 days'
        ELSE now() - INTERVAL '5 days'
    END
FROM generate_series(1, 25000) AS g;

INSERT INTO file_node (project_id, name, created_at, trashed_at, parent)
SELECT
    1 + ((g - 1) % 5000),
    'folder_' || g,
    now() - ((100000 - g) * INTERVAL '2 minutes'),
    NULL,
    NULL
FROM generate_series(1, 10000) AS g;

INSERT INTO file_node (project_id, name, created_at, trashed_at, parent)
SELECT
    1 + (((g - 1) % 10000) % 5000),
    'file_' || g || (ARRAY['.pdf', '.docx', '.md', '.txt', '.csv'])[1 + (g % 5)],
    now() - ((90000 - g) * INTERVAL '2 minutes'),
    CASE WHEN g % 20 = 0 THEN now() - ((g % 30) * INTERVAL '1 day') ELSE NULL END,
    1 + ((g - 1) % 10000)
FROM generate_series(1, 90000) AS g;

INSERT INTO roles_in_node (node_id, user_id, role_type, joined_at)
SELECT
    1 + ((g - 1) % 10000),
    1 + (((g - 1) + (g / 10000) * 7) % 2000),
    (ARRAY['viewer', 'comment', 'redactor', 'admin'])[1 + (g % 4)]::role_type,
    now() - ((25000 - g) * INTERVAL '3 minutes')
FROM generate_series(1, 25000) AS g
ON CONFLICT (node_id, user_id) DO NOTHING;

INSERT INTO snapshot (file_id, version, size, object_key, hash, modified_at, modified_by)
SELECT
    g,
    1,
    1024 + ((g * 137) % 10485760),
    's3://searchive/v1/' || g || '.bin',
    CASE
        WHEN g % 10 = 0 THEN md5('shared_blob_' || (g % 500)) || md5('shared_blob_' || (g % 500))
        ELSE md5('v1_hash_' || g) || md5('v1_salt_' || g)
    END,
    now() - ((150000 - g) * INTERVAL '1 minute'),
    1 + (g % 2000)
FROM generate_series(1, 100000) AS g;

INSERT INTO snapshot (file_id, version, size, object_key, hash, modified_at, modified_by)
SELECT
    g,
    2,
    2048 + ((g * 251) % 10485760),
    's3://searchive/v2/' || g || '.bin',
    md5('v2_hash_' || g) || md5('v2_salt_' || g),
    now() - ((50000 - g) * INTERVAL '1 minute'),
    1 + ((g + 13) % 2000)
FROM generate_series(1, 50000) AS g;

INSERT INTO file_content (snapshot_id, extracted_text, tags, created_at)
SELECT
    g,
    CASE
        WHEN g % 500 = 0 THEN
            'quarterly_audit_2026 confidential financial compliance report postgres indexing benchmark document #' || g
        WHEN g % 200 = 0 THEN
            'cryptography_whitepaper distributed archive storage architecture specification version #' || g
        ELSE
            'standard archive document content project notes meeting summary draft file #' || g
            || ' section ' || (ARRAY['alpha', 'beta', 'gamma', 'delta', 'epsilon'])[1 + (g % 5)]
    END,
    CASE
        WHEN g % 500 = 0 THEN ARRAY['audit', 'finance', '2026', 'urgent']
        WHEN g % 100 = 0 THEN ARRAY['legal', 'contract', 'verified']
        WHEN g % 10 = 0  THEN ARRAY['draft', 'internal']
        ELSE ARRAY['archive', 'general']
    END,
    now() - ((150000 - g) * INTERVAL '1 minute')
FROM generate_series(1, 150000) AS g;

INSERT INTO processing_job (snapshot_id, status, error_message, acquired_at, created_at)
SELECT
    g,
    CASE
        WHEN g > 149700 THEN 'pending'::job_status
        WHEN g > 149250 THEN 'acquired'::job_status
        WHEN g % 100 = 0 THEN 'failed'::job_status
        ELSE 'done'::job_status
    END,
    CASE WHEN g % 100 = 0 AND g <= 149250 THEN 'OCR parser timeout' ELSE NULL END,
    CASE WHEN g <= 149700 THEN now() - ((150000 - g) * INTERVAL '30 seconds') ELSE NULL END,
    now() - ((150000 - g) * INTERVAL '30 seconds')
FROM generate_series(1, 150000) AS g;

INSERT INTO file_lock (file_id, locked_by, status, created_at, expires_at)
SELECT
    g,
    1 + (g % 2000),
    CASE
        WHEN g <= 2000 THEN 'active'::lock_status
        WHEN g % 2 = 0 THEN 'released'::lock_status
        ELSE 'expired'::lock_status
    END,
    now() - ((40000 - g) * INTERVAL '2 minutes'),
    CASE
        WHEN g <= 500  THEN now() - INTERVAL '5 minutes'   -- активные, но уже просроченные
        WHEN g <= 2000 THEN now() + INTERVAL '15 minutes'  -- активные валидные
        ELSE now() - INTERVAL '1 hour'
    END
FROM generate_series(1, 40000) AS g;

INSERT INTO file_comment (snapshot_id, file_id, author_id, content, created_at)
SELECT
    1 + ((g - 1) % 100000),
    1 + ((g - 1) % 100000),
    1 + (g % 2000),
    'Review comment #' || g || ' on snapshot version.',
    now() - ((100000 - g) * INTERVAL '1 minute')
FROM generate_series(1, 100000) AS g;

INSERT INTO ticket (target_file_id, project_id, user_id, created_at, expires_at, status, object_key, size, hash, file_name, completed_at)
SELECT
    1 + ((g - 1) % 100000),
    1 + ((g - 1) % 5000),
    1 + ((g - 1) % 2000),
    now() - ((60000 - g) * INTERVAL '2 minutes'),
    CASE
        WHEN g > 59000 THEN now() + INTERVAL '1 hour'
        WHEN g > 55200 THEN now() - INTERVAL '10 minutes'
        ELSE now() - INTERVAL '1 day'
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
    md5('ticket_' || g) || md5('ticket_s_' || g),
    'upload_' || g || '.pdf',
    CASE
        WHEN g <= 55200 AND g % 10 NOT IN (0, 1) THEN now() - ((60000 - g) * INTERVAL '1 minute')
        ELSE NULL
    END
FROM generate_series(1, 60000) AS g;

INSERT INTO abuse_report (
    file_id, snapshot_id, reporter_id, reason, status, moderator_id,
    appeal_text, appealed_at, decision, resolution_actions, resolution, created_at, resolved_at
)
SELECT
    1 + ((g - 1) % 100000),
    1 + ((g - 1) % 100000),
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
    CASE WHEN g % 50 = 0 AND g <= 36000 THEN 'Please reconsider' ELSE NULL END,
    CASE WHEN g % 50 = 0 AND g <= 36000 THEN now() - INTERVAL '2 days' ELSE NULL END,
    CASE
        WHEN g > 36000 THEN NULL
        WHEN g % 50 = 0 THEN 'overturned'::report_decision
        WHEN g % 3 = 0  THEN 'dismissed'::report_decision
        ELSE 'action_taken'::report_decision
    END,
    CASE
        WHEN g > 36000 THEN '{}'::moderation_action[]
        WHEN g % 50 = 0 THEN ARRAY['content_restored']::moderation_action[]
        WHEN g % 3 = 0  THEN '{}'::moderation_action[]
        WHEN g % 6 = 1  THEN ARRAY['content_removed', 'author_banned']::moderation_action[]
        WHEN g % 6 = 2  THEN ARRAY['content_removed', 'author_warned']::moderation_action[]
        WHEN g % 6 = 4  THEN ARRAY['content_removed']::moderation_action[]
        ELSE ARRAY['reporter_warned']::moderation_action[]
    END,
    CASE WHEN g <= 36000 THEN 'Reviewed by moderator' ELSE NULL END,
    now() - ((40000 - g) * INTERVAL '5 minutes'),
    CASE WHEN g <= 36000 THEN now() - ((40000 - g) * INTERVAL '4 minutes') ELSE NULL END
FROM generate_series(1, 40000) AS g;

INSERT INTO activity_log (project_id, file_id, user_id, action, details, created_at)
SELECT
    1 + ((g * 17) % 5000),
    1 + ((g * 31) % 100000),
    1 + ((g * 13) % 2000),
    (ARRAY['file.uploaded', 'snapshot.created', 'file.downloaded', 'file.locked', 'file.trashed', 'comment.added'])[1 + (g % 6)],
    jsonb_build_object('seq', g, 'ip', '10.0.' || ((g / 255) % 255) || '.' || (g % 255)),
    now() - ((300000 - g) * INTERVAL '50 seconds')
FROM generate_series(1, 300000) AS g;

-- Включаем пользовательские триггеры обратно
ALTER TABLE app_user     ENABLE TRIGGER USER;
ALTER TABLE file_node    ENABLE TRIGGER USER;
ALTER TABLE snapshot     ENABLE TRIGGER USER;
ALTER TABLE ticket       ENABLE TRIGGER USER;
ALTER TABLE file_comment ENABLE TRIGGER USER;
ALTER TABLE abuse_report ENABLE TRIGGER USER;

COMMIT;

VACUUM ANALYZE;
