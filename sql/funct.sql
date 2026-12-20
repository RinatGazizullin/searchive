-- 1. Сводка квоты пользователя (по владельцу blob и активным тикетам его проектов)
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

-- 2. Захват или продление блокировки файла (FR-21, FR-22, FR-23; по умолчанию 2 часа)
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

-- 3. Захват следующей готовой задачи из очереди с арендой (REL-2, REL-4)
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

-- 4. Фиксация ошибки выполнения задачи с экспоненциальным backoff (REL-6)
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

-- 5. Полный путь до узла в иерархии проекта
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

-- 6. Построение взвешенного русско-английского tsvector для полнотекстового поиска (FR-37, FR-40, FR-41)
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

-- 7. Поиск по последним версиям доступных пользователю не удалённых файлов (FR-37..FR-41)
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
      -- Только последняя версия файла
      AND NOT EXISTS (
          SELECT 1
          FROM snapshot s2
          WHERE s2.file_id = s.file_id
            AND s2.version > s.version
      )
      -- Ни одна из родительских папок не находится в корзине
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
      -- Проверка прав доступа пользователя (владелец, публичный проект, участник проекта, доступ на узел/папку)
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
      -- Фильтры поиска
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

-- 8. Истечение просроченных записей и возврат зависших задач воркеров (REL-4)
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

-- 9. Лента синхронизации и уведомлений пользователя с момента p_since (FR-14)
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
