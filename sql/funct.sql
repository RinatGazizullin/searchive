-- Статистика пользователя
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

    SELECT COALESCE(SUM(s.size), 0)::BIGINT
    INTO v_used
    FROM snapshot s
    JOIN file_node fn ON fn.id = s.file_id
    JOIN project p    ON p.id = fn.project_id
    WHERE p.owner_id = p_user_id;

    SELECT COALESCE(SUM(t.size), 0)::BIGINT
    INTO v_reserved
    FROM ticket t
    WHERE t.user_id = p_user_id
      AND t.status IN ('pending', 'uploaded')
      AND t.expires_at > now();

    RETURN QUERY
    SELECT v_total,
           v_used,
           v_reserved,
           GREATEST(0::BIGINT, v_total - v_used - v_reserved);
END;
$$;

-- Заблокировать файл
CREATE OR REPLACE FUNCTION acquire_file_lock(
    p_file_id BIGINT,
    p_user_id BIGINT,
    p_ttl     INTERVAL DEFAULT INTERVAL '15 minutes'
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
        RAISE EXCEPTION 'File node % does not exist', p_file_id USING ERRCODE = 'P0002';
    END IF;

    IF v_node_type <> 'file'::node_type THEN
        RAISE EXCEPTION 'Cannot lock non-file node % (type: %)', p_file_id, v_node_type
            USING ERRCODE = 'P0001';
    END IF;

    IF v_trashed_at IS NOT NULL THEN
        RAISE EXCEPTION 'Cannot lock trashed file node %', p_file_id USING ERRCODE = 'P0001';
    END IF;

    UPDATE file_lock
    SET status = 'expired'
    WHERE file_id = p_file_id
      AND status = 'active'
      AND expires_at IS NOT NULL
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

-- Получить самую старую задачу
CREATE OR REPLACE FUNCTION acquire_next_processing_job()
RETURNS TABLE (
    job_id      BIGINT,
    snapshot_id BIGINT,
    object_key  TEXT,
    file_id     BIGINT
)
LANGUAGE sql
AS $$
    WITH next_job AS (
        SELECT pj.id
        FROM processing_job pj
        WHERE pj.status = 'pending'
        ORDER BY pj.created_at ASC
        FOR UPDATE SKIP LOCKED
        LIMIT 1
    ),
    updated AS (
        UPDATE processing_job pj
        SET status      = 'acquired',
            acquired_at = now()
        FROM next_job
        WHERE pj.id = next_job.id
        RETURNING pj.id, pj.snapshot_id
    )
    SELECT u.id, u.snapshot_id, s.object_key, s.file_id
    FROM updated u
    JOIN snapshot s ON s.id = u.snapshot_id;
$$;

-- Получить путь файла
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

-- ПРОВЕРИТЬ: поиск по контенту
CREATE OR REPLACE FUNCTION search_project_files(
    p_project_id BIGINT,
    p_query      TEXT,
    p_tags       TEXT[] DEFAULT NULL,
    p_limit      INT DEFAULT 20
)
RETURNS TABLE (
    file_id     BIGINT,
    file_name   TEXT,
    snapshot_id BIGINT,
    version     INT,
    rank        REAL,
    tags        TEXT[]
)
LANGUAGE sql
STABLE
AS $$
    SELECT fn.id AS file_id,
           fn.name AS file_name,
           s.id AS snapshot_id,
           s.version,
           ts_rank(fc.search_vector, plainto_tsquery('simple', p_query)) AS rank,
           fc.tags
    FROM file_content fc
    JOIN snapshot s   ON s.id = fc.snapshot_id
    JOIN file_node fn ON fn.id = s.file_id
    WHERE fn.project_id = p_project_id
      AND fn.trashed_at IS NULL
      AND (p_query IS NULL OR p_query = '' OR fc.search_vector @@ plainto_tsquery('simple', p_query))
      AND (p_tags IS NULL OR fc.tags @> p_tags)
    ORDER BY rank DESC, s.modified_at DESC
    LIMIT p_limit;
$$;

-- Перевод истекающих обьектов
CREATE OR REPLACE FUNCTION expire_stale_records()
RETURNS TABLE (
    expired_locks       INT,
    expired_tickets     INT,
    expired_invitations INT
)
LANGUAGE plpgsql
AS $$
DECLARE
    v_locks       INT;
    v_tickets     INT;
    v_invitations INT;
BEGIN
    UPDATE file_lock
    SET status = 'expired'
    WHERE status = 'active'
      AND expires_at IS NOT NULL
      AND expires_at <= now();
    GET DIAGNOSTICS v_locks = ROW_COUNT;

    UPDATE ticket
    SET status = 'expired'
    WHERE status IN ('pending', 'uploaded')
      AND expires_at <= now();
    GET DIAGNOSTICS v_tickets = ROW_COUNT;

    UPDATE project_invitation
    SET status = 'expired'
    WHERE status = 'pending'
      AND expires_at IS NOT NULL
      AND expires_at <= now();
    GET DIAGNOSTICS v_invitations = ROW_COUNT;

    RETURN QUERY SELECT v_locks, v_tickets, v_invitations;
END;
$$;
