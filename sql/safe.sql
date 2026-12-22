-- Инициализация настроек для нового пользователя
CREATE OR REPLACE FUNCTION trg_app_user_init_settings()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_settings_id BIGINT;
BEGIN
    IF NEW.settings_id IS NULL THEN
        INSERT INTO settings (theme, palette)
        VALUES ('system', 'sapphire')
        RETURNING id INTO v_settings_id;

        NEW.settings_id := v_settings_id;
    END IF;
    RETURN NEW;
END;
$$;

DROP TRIGGER IF EXISTS app_user_init_settings ON app_user;
CREATE TRIGGER app_user_init_settings
    BEFORE INSERT ON app_user
    FOR EACH ROW
    EXECUTE FUNCTION trg_app_user_init_settings();

-- Проверка иерархии file_node (папка/проект/циклы) + обновление updated_at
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

DROP TRIGGER IF EXISTS file_node_check_hierarchy ON file_node;
CREATE TRIGGER file_node_check_hierarchy
    BEFORE INSERT OR UPDATE ON file_node
    FOR EACH ROW
    EXECUTE FUNCTION trg_file_node_check_hierarchy();

-- Проверка узла и автоувеличение версии снапшота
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

DROP TRIGGER IF EXISTS snapshot_before_insert ON snapshot;
CREATE TRIGGER snapshot_before_insert
    BEFORE INSERT ON snapshot
    FOR EACH ROW
    EXECUTE FUNCTION trg_snapshot_before_insert();

-- Постановка задачи обработки снапшота и запись события snapshot.created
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

DROP TRIGGER IF EXISTS snapshot_after_insert ON snapshot;
CREATE TRIGGER snapshot_after_insert
    AFTER INSERT ON snapshot
    FOR EACH ROW
    EXECUTE FUNCTION trg_snapshot_after_insert();

-- Атомарный учёт blob.ref_count, проверка владельца blob и постановка delete_blob (FR-9, FR-10, REL-8)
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

            -- Детерминированный порядок блокировки строк blob для исключения взаимных блокировок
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

DROP TRIGGER IF EXISTS snapshot_after_delete ON snapshot;
DROP TRIGGER IF EXISTS snapshot_sync_blob_ref ON snapshot;
CREATE TRIGGER snapshot_sync_blob_ref
    AFTER INSERT OR UPDATE OF blob_id, file_id OR DELETE ON snapshot
    FOR EACH ROW
    EXECUTE FUNCTION trg_snapshot_sync_blob_ref();

-- Проверка квоты владельца проекта при создании тикета загрузки (с блокировкой FOR UPDATE)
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

        -- Сериализуем проверки квоты по владельцу проекта для предотвращения гонок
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

DROP TRIGGER IF EXISTS ticket_check_quota ON ticket;
CREATE TRIGGER ticket_check_quota
    BEFORE INSERT ON ticket
    FOR EACH ROW
    EXECUTE FUNCTION trg_ticket_check_quota();

-- Синхронизация и валидация file_comment.file_id относительно snapshot.file_id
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

DROP TRIGGER IF EXISTS file_comment_sync_file_id ON file_comment;
CREATE TRIGGER file_comment_sync_file_id
    BEFORE INSERT OR UPDATE OF snapshot_id, file_id ON file_comment
    FOR EACH ROW
    EXECUTE FUNCTION trg_file_comment_sync_file_id();

-- Автозаполнение resolved_at при закрытии жалобы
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

DROP TRIGGER IF EXISTS abuse_report_timestamps ON abuse_report;
CREATE TRIGGER abuse_report_timestamps
    BEFORE UPDATE ON abuse_report
    FOR EACH ROW
    EXECUTE FUNCTION trg_abuse_report_timestamps();

-- Аудит жизненного цикла узлов file_node в activity_log (FR-14, FR-15)
CREATE OR REPLACE FUNCTION trg_file_node_sync_audit()
RETURNS TRIGGER
LANGUAGE plpgsql
AS $$
DECLARE
    v_actor_id BIGINT;
BEGIN
    BEGIN
        v_actor_id := NULLIF(current_setting('app.current_user_id', true), '')::BIGINT;
    EXCEPTION WHEN others THEN
        v_actor_id := NULL;
    END;

    IF TG_OP = 'INSERT' THEN
        INSERT INTO activity_log (project_id, file_id, user_id, action, details)
        VALUES (
            NEW.project_id,
            NEW.id,
            COALESCE(NEW.created_by, v_actor_id),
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
            INSERT INTO activity_log (project_id, file_id, user_id, action, details)
            VALUES (
                NEW.project_id,
                NEW.id,
                v_actor_id,
                'file.renamed',
                jsonb_build_object('old_name', OLD.name, 'new_name', NEW.name)
            );
        END IF;

        IF NEW.parent IS DISTINCT FROM OLD.parent THEN
            INSERT INTO activity_log (project_id, file_id, user_id, action, details)
            VALUES (
                NEW.project_id,
                NEW.id,
                v_actor_id,
                'file.moved',
                jsonb_build_object('old_parent', OLD.parent, 'new_parent', NEW.parent, 'name', NEW.name)
            );
        END IF;

        IF OLD.trashed_at IS NULL AND NEW.trashed_at IS NOT NULL THEN
            INSERT INTO activity_log (project_id, file_id, user_id, action, details)
            VALUES (
                NEW.project_id,
                NEW.id,
                v_actor_id,
                'file.trashed',
                jsonb_build_object('name', NEW.name, 'trashed_at', NEW.trashed_at)
            );
        ELSIF OLD.trashed_at IS NOT NULL AND NEW.trashed_at IS NULL THEN
            INSERT INTO activity_log (project_id, file_id, user_id, action, details)
            VALUES (
                NEW.project_id,
                NEW.id,
                v_actor_id,
                'file.restored',
                jsonb_build_object('name', NEW.name)
            );
        END IF;

        RETURN NEW;
    END IF;

    IF TG_OP = 'DELETE' THEN
        IF EXISTS (SELECT 1 FROM project WHERE id = OLD.project_id) THEN
            INSERT INTO activity_log (project_id, file_id, user_id, action, details)
            VALUES (
                OLD.project_id,
                NULL,
                v_actor_id,
                'file.deleted',
                jsonb_build_object(
                    'file_id', OLD.id,
                    'name', OLD.name,
                    'node_type', OLD.node_type,
                    'parent', OLD.parent
                )
            );
        END IF;
        RETURN OLD;
    END IF;

    RETURN NULL;
END;
$$;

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

-- Проверка принадлежности узла указанному проекту (invitation, access_request)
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

-- Проверка принадлежности узлов тикета загрузки проекту и их типов (folder/file)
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

DROP TRIGGER IF EXISTS ticket_check_nodes ON ticket;
CREATE TRIGGER ticket_check_nodes
    BEFORE INSERT OR UPDATE OF project_id, parent_id, target_file_id ON ticket
    FOR EACH ROW
    EXECUTE FUNCTION trg_ticket_check_nodes();

-- Проверка согласованности ссылок project_id, file_id и snapshot_id в abuse_report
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

DROP TRIGGER IF EXISTS abuse_report_check_refs ON abuse_report;
CREATE TRIGGER abuse_report_check_refs
    BEFORE INSERT OR UPDATE OF project_id, file_id, snapshot_id ON abuse_report
    FOR EACH ROW
    EXECUTE FUNCTION trg_abuse_report_check_refs();
