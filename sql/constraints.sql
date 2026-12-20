-- одни настройки, один юзер
ALTER TABLE app_user
    ADD CONSTRAINT uq_app_user_settings UNIQUE (settings_id);

-- у одного владельца не может быть двух проектов с одинаковым названием
ALTER TABLE project
    ADD CONSTRAINT uq_project_owner_name UNIQUE (owner_id, name);

-- нельзя пригласить самого себя
ALTER TABLE project_invitation
    ADD CONSTRAINT chk_invitation_not_self CHECK (inviter_id IS NULL OR inviter_id <> invitee_id);

-- нельзя отправить два одновременных pending-инвайта одному юзеру в один проект
CREATE UNIQUE INDEX uq_invitation_pending_per_user
    ON project_invitation (project_id, invitee_id)
    WHERE status = 'pending';

-- нельзя дважды принять одного юзера в один и тот же проект
CREATE UNIQUE INDEX uq_invitation_accepted_per_user
    ON project_invitation (project_id, invitee_id)
    WHERE status = 'accepted';

-- размер квоты должен быть положительным
ALTER TABLE quota
    ADD CONSTRAINT chk_quota_capacity_positive CHECK (capacity > 0);

-- только одна бессрочная квота на юзера, временные можно добавлять
CREATE UNIQUE INDEX uq_quota_base_per_user
    ON quota (user_id)
    WHERE expires_at IS NULL;

-- файл/папка не может быть родителем сам себе
ALTER TABLE file_node
    ADD CONSTRAINT chk_file_node_not_self_parent CHECK (parent IS NULL OR parent <> id);

-- в одной папке не может быть двух живых файлов с одним именем
CREATE UNIQUE INDEX uq_file_node_active_name
    ON file_node (project_id, parent, name) NULLS NOT DISTINCT
    WHERE trashed_at IS NULL;

-- версия > 0, размер >= 0, без дублей версий у файла и с уникальным ключом в S3
ALTER TABLE snapshot
    ADD CONSTRAINT chk_snapshot_version_positive CHECK (version > 0),
    ADD CONSTRAINT chk_snapshot_size_non_negative CHECK (size >= 0),
    ADD CONSTRAINT uq_snapshot_file_version UNIQUE (file_id, version),
    ADD CONSTRAINT uq_snapshot_object_key UNIQUE (object_key);

-- на один файл только одна активная блокировка
CREATE UNIQUE INDEX uq_file_lock_active_per_file
    ON file_lock (file_id)
    WHERE status = 'active';

-- один контент на один снапшот
ALTER TABLE file_content
    ADD CONSTRAINT uq_file_content_snapshot UNIQUE (snapshot_id);

-- один и тот же снапшот не должен дважды стоять в очереди обработки
CREATE UNIQUE INDEX uq_processing_job_active_snapshot
    ON processing_job (snapshot_id)
    WHERE status IN ('pending', 'acquired');

-- защита от спама: не больше одной открытой жалобы от юзера на один файл
CREATE UNIQUE INDEX uq_abuse_report_open_per_reporter_file
    ON abuse_report (reporter_id, file_id)
    WHERE status IN ('pending', 'reviewing')
      AND reporter_id IS NOT NULL
      AND file_id IS NOT NULL;
