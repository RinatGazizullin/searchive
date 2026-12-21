-- +goose Up

-- +goose StatementBegin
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
        RETURN OLD;
    END IF;

    RETURN NULL;
END;
$$;
-- +goose StatementEnd

-- +goose Down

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
