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

-- Добавления настроек для нового пользователя
DROP TRIGGER IF EXISTS app_user_init_settings ON app_user;
CREATE TRIGGER app_user_init_settings
    BEFORE INSERT ON app_user
    FOR EACH ROW
    EXECUTE FUNCTION trg_app_user_init_settings();

CREATE OR REPLACE FUNCTION trg_file_node_check_hierarchy()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_parent_project BIGINT;
    v_parent_type    node_type;
    v_has_cycle      BOOLEAN;
BEGIN
    IF TG_OP = 'UPDATE' AND OLD.node_type = 'folder' AND NEW.node_type <> 'folder' THEN
        IF EXISTS (SELECT 1 FROM file_node WHERE parent = NEW.id) THEN
            RAISE EXCEPTION 'Cannot change node % from folder to % while it has children',
                NEW.id, NEW.node_type
                USING ERRCODE = 'P0001';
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

    IF TG_OP = 'UPDATE' AND NEW.id IS NOT NULL THEN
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

-- Проверка отсутствия цикла в ФС
DROP TRIGGER IF EXISTS file_node_check_hierarchy ON file_node;
CREATE TRIGGER file_node_check_hierarchy
    BEFORE INSERT OR UPDATE OF parent, project_id, node_type ON file_node
    FOR EACH ROW
    EXECUTE FUNCTION trg_file_node_check_hierarchy();

CREATE OR REPLACE FUNCTION trg_snapshot_before_insert()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.version IS NULL THEN
        PERFORM 1 FROM file_node WHERE id = NEW.file_id FOR UPDATE;

        SELECT COALESCE(MAX(version), 0) + 1
        INTO NEW.version
        FROM snapshot
        WHERE file_id = NEW.file_id;
    END IF;
    RETURN NEW;
END;
$$;

-- Автоувеличение версии
DROP TRIGGER IF EXISTS snapshot_before_insert ON snapshot;
CREATE TRIGGER snapshot_before_insert
    BEFORE INSERT ON snapshot
    FOR EACH ROW
    EXECUTE FUNCTION trg_snapshot_before_insert();

CREATE OR REPLACE FUNCTION trg_snapshot_after_insert()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_project_id BIGINT;
BEGIN
    INSERT INTO processing_job (snapshot_id, status)
    VALUES (NEW.id, 'pending');

    SELECT project_id INTO v_project_id
    FROM file_node
    WHERE id = NEW.file_id;

    INSERT INTO activity_log (project_id, file_id, user_id, action, details)
    VALUES (
        v_project_id,
        NEW.file_id,
        NEW.modified_by,
        'snapshot.created',
        jsonb_build_object(
            'snapshot_id', NEW.id,
            'version', NEW.version,
            'size', NEW.size
        )
    );

    RETURN NEW;
END;
$$;

-- Добавление новой задачи
DROP TRIGGER IF EXISTS snapshot_after_insert ON snapshot;
CREATE TRIGGER snapshot_after_insert
    AFTER INSERT ON snapshot
    FOR EACH ROW
    EXECUTE FUNCTION trg_snapshot_after_insert();

CREATE OR REPLACE FUNCTION trg_ticket_check_quota()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_total     BIGINT;
    v_used      BIGINT;
    v_reserved  BIGINT;
    v_available BIGINT;
BEGIN
    IF NEW.status IN ('pending', 'uploaded') THEN
        SELECT COALESCE(SUM(q.capacity), 0)::BIGINT
        INTO v_total
        FROM quota q
        WHERE q.user_id = NEW.user_id
          AND (q.expires_at IS NULL OR q.expires_at > now());

        SELECT COALESCE(SUM(s.size), 0)::BIGINT
        INTO v_used
        FROM snapshot s
        JOIN file_node fn ON fn.id = s.file_id
        JOIN project p    ON p.id = fn.project_id
        WHERE p.owner_id = NEW.user_id;

        SELECT COALESCE(SUM(t.size), 0)::BIGINT
        INTO v_reserved
        FROM ticket t
        WHERE t.user_id = NEW.user_id
          AND t.status IN ('pending', 'uploaded')
          AND t.expires_at > now();

        v_available := GREATEST(0::BIGINT, v_total - v_used - v_reserved);

        IF v_available < NEW.size THEN
            RAISE EXCEPTION 'Quota exceeded for user %: requested % bytes, available % bytes',
                NEW.user_id, NEW.size, v_available
                USING ERRCODE = 'P0001';
        END IF;
    END IF;
    RETURN NEW;
END;
$$;

-- Достаточно ли свободного места
DROP TRIGGER IF EXISTS ticket_check_quota ON ticket;
CREATE TRIGGER ticket_check_quota
    BEFORE INSERT ON ticket
    FOR EACH ROW
    EXECUTE FUNCTION trg_ticket_check_quota();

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

-- Проверка полей FILE_COMMENT
DROP TRIGGER IF EXISTS file_comment_sync_file_id ON file_comment;
CREATE TRIGGER file_comment_sync_file_id
    BEFORE INSERT OR UPDATE OF snapshot_id, file_id ON file_comment
    FOR EACH ROW
    EXECUTE FUNCTION trg_file_comment_sync_file_id();

CREATE OR REPLACE FUNCTION trg_abuse_report_timestamps()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
    IF NEW.status = 'closed' AND OLD.status <> 'closed' AND NEW.resolved_at IS NULL THEN
        NEW.resolved_at := now();
    END IF;

    IF NEW.appeal_text IS NOT NULL AND OLD.appeal_text IS NULL AND NEW.appealed_at IS NULL THEN
        NEW.appealed_at := now();
    END IF;

    RETURN NEW;
END;
$$;

-- Автозаполнение данные репорта
DROP TRIGGER IF EXISTS abuse_report_timestamps ON abuse_report;
CREATE TRIGGER abuse_report_timestamps
    BEFORE UPDATE ON abuse_report
    FOR EACH ROW
    EXECUTE FUNCTION trg_abuse_report_timestamps();

CREATE OR REPLACE FUNCTION trg_file_node_trash_audit()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
BEGIN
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
END;
$$;

-- Удаление файлов
DROP TRIGGER IF EXISTS file_node_trash_audit ON file_node;
CREATE TRIGGER file_node_trash_audit
    AFTER UPDATE OF trashed_at ON file_node
    FOR EACH ROW
    EXECUTE FUNCTION trg_file_node_trash_audit();
