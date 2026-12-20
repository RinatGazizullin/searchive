-- публичные проекты: листаем по дате, приватные не трогаем
CREATE INDEX idx_project_public
    ON project (created_at)
    WHERE project_type = 'public';

-- входящие приглашения юзера (фильтр по юзеру и статусу)
CREATE INDEX idx_invitation_invitee
    ON project_invitation (invitee_id, status);

-- корзина проекта: только удалённые файлы, сортировка по дате удаления
CREATE INDEX idx_file_node_trashed
    ON file_node (project_id, trashed_at)
    WHERE trashed_at IS NOT NULL;

-- поиск снапшотов по хэшу (дедупликация)
CREATE INDEX idx_snapshot_hash
    ON snapshot (hash);

-- все комментарии к файлу по порядку
CREATE INDEX idx_comment_file
    ON file_comment (file_id, created_at);

-- полнотекстовый поиск по тексту файла
CREATE INDEX idx_content_search
    ON file_content USING GIN (search_vector);

-- поиск файлов по тегам
CREATE INDEX idx_content_tags
    ON file_content USING GIN (tags);

-- очередь воркеров: берём самую старую pending-задачу, готовые не трогаем
CREATE INDEX idx_job_pending
    ON processing_job (created_at)
    WHERE status = 'pending';

-- активные загрузки юзера (подсчёт резерва по квоте)
CREATE INDEX idx_ticket_user
    ON ticket (user_id, status);

-- очередь модератору: жалобы по статусу и категории, старые первыми
CREATE INDEX idx_report_queue
    ON abuse_report (status, reason, created_at);

-- лента последних событий в проекте
CREATE INDEX idx_log_project
    ON activity_log (project_id, created_at);

-- хронология логов за период
CREATE INDEX idx_log_created_brin
    ON activity_log USING BRIN (created_at);
