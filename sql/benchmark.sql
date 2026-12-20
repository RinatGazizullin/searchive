\echo ' Q1: Активные квоты пользователя (idx_quota_user) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT COALESCE(SUM(capacity), 0) AS total_capacity
FROM quota
WHERE user_id = 42
  AND (expires_at IS NULL OR expires_at > now());

\echo ' Q2: Лента последних 20 публичных проектов (idx_project_public) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, name, owner_id, created_at
FROM project
WHERE project_type = 'public'
ORDER BY created_at DESC
LIMIT 20;

\echo ' Q3: Список проектов, в которых участвует пользователь (idx_project_member_user) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT project_id, role_type, joined_at
FROM project_member
WHERE user_id = 42;

\echo ' Q4: Входящие pending-приглашения пользователя (idx_invitation_invitee) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, project_id, node_id, inviter_id, role, created_at
FROM invitation
WHERE invitee_id = 42 AND status = 'pending'
ORDER BY created_at DESC;

\echo ' Q5: Поиск просроченных pending-приглашений (idx_invitation_pending_expires) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, project_id, invitee_id, expires_at
FROM invitation
WHERE status = 'pending' AND expires_at <= now()
ORDER BY expires_at ASC
LIMIT 50;

\echo ' Q6: История одобренных запросов доступа к проекту (idx_access_request_project) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, node_id, requester_id, granted_role, created_at, reviewed_at
FROM access_request
WHERE project_id = 100 AND status = 'approved'
ORDER BY created_at DESC;

\echo ' Q7: История запросов доступа конкретного заявителя (idx_access_request_requester) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, project_id, status, created_at
FROM access_request
WHERE requester_id = 142
ORDER BY created_at DESC
LIMIT 20;

\echo ' Q8: Входящие предложения передачи владения пользователю (idx_ownership_transfer_to_user) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, project_id, from_user_id, created_at
FROM ownership_transfer
WHERE to_user_id = 51 AND status = 'pending'
ORDER BY created_at DESC;

\echo ' Q9: Просроченные предложения передачи владения (idx_ownership_transfer_pending_expires) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, project_id, expires_at
FROM ownership_transfer
WHERE status = 'pending' AND expires_at <= now()
ORDER BY expires_at ASC
LIMIT 50;

\echo ' Q10: Поиск дочерних узлов папки по parent (idx_file_node_parent_fk) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, name, node_type, trashed_at
FROM file_node
WHERE parent = 500;

\echo ' Q11: Просмотр корзины проекта (idx_file_node_trashed) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, name, trashed_at
FROM file_node
WHERE project_id = 100 AND trashed_at IS NOT NULL
ORDER BY trashed_at DESC;

\echo ' Q12: Файлы и папки, доступные пользователю напрямую (idx_roles_in_node_user) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT node_id, role_type, joined_at
FROM roles_in_node
WHERE user_id = 42;

\echo ' Q13: Поиск файлов и папок по пользовательскому тегу (idx_user_tag_tag) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT node_id, tag
FROM user_tag
WHERE tag = 'audit'
ORDER BY node_id DESC
LIMIT 50;

\echo ' Q14: Подсчёт занятого объёма активных блоков владельца (idx_blob_owner_active) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT COALESCE(SUM(size), 0) AS used_bytes
FROM blob
WHERE owner_id = 100 AND ref_count > 0;

\echo ' Q15: Поиск дубликатов блоков владельца по SHA-256 хэшу (idx_blob_owner_hash) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, object_key, size, ref_count
FROM blob
WHERE owner_id = 100
  AND hash = md5('shared_blob_100') || md5('shared_blob_100');

\echo ' Q16: Поиск версий файла, ссылающихся на блок данных (idx_snapshot_blob) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, file_id, version, modified_at
FROM snapshot
WHERE blob_id = 5000;

\echo ' Q17: Поиск просроченных активных блокировок файлов (idx_file_lock_active_expires) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, file_id, locked_by, expires_at
FROM file_lock
WHERE status = 'active' AND expires_at <= now()
ORDER BY expires_at ASC
LIMIT 50;

\echo ' Q18: Комментарии к файлу в хронологическом порядке (idx_comment_file) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, snapshot_id, author_id, content, created_at
FROM file_comment
WHERE file_id = 15000
ORDER BY created_at DESC;

\echo ' Q19: Комментарии к конкретной версии файла (idx_comment_snapshot) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, author_id, content, created_at
FROM file_comment
WHERE snapshot_id = 5000
ORDER BY created_at ASC;

\echo ' Q20: Полнотекстовый поиск по содержимому файлов (idx_content_search) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT fc.snapshot_id, fn.name, ts_rank(fc.search_vector, plainto_tsquery('english', 'quarterly_audit_2026')) AS rank
FROM file_content fc
JOIN snapshot s   ON s.id = fc.snapshot_id
JOIN file_node fn ON fn.id = s.file_id
WHERE fc.search_vector @@ plainto_tsquery('english', 'quarterly_audit_2026')
ORDER BY rank DESC
LIMIT 20;

\echo ' Q21: Поиск изображений по автоматическим тегам классификатора (idx_content_auto_tags) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT snapshot_id, auto_tags
FROM file_content
WHERE auto_tags @> ARRAY['audit', 'urgent']
LIMIT 50;

\echo ' Q22: Фильтрация изображений по диапазону даты съёмки EXIF (idx_content_taken_at) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT snapshot_id, taken_at, camera_model
FROM file_content
WHERE taken_at BETWEEN now() - INTERVAL '7 days' AND now()
ORDER BY taken_at DESC
LIMIT 50;

\echo ' Q23: Захват следующей готовой задачи из очереди воркером (idx_job_pending) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, job_type, snapshot_id, target_object_key, next_retry_at
FROM processing_job
WHERE status = 'pending'
  AND next_retry_at <= now()
ORDER BY next_retry_at ASC
LIMIT 1;

\echo ' Q24: Поиск зависших задач с истёкшим сроком выполнения (idx_job_acquired_lease) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, snapshot_id, attempts, lease_expires_at
FROM processing_job
WHERE status = 'acquired'
  AND lease_expires_at <= now()
ORDER BY lease_expires_at ASC
LIMIT 50;

\echo ' Q25: Получение статуса обработки конкретной версии файла (idx_job_snapshot_created) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, status, error_message, created_at
FROM processing_job
WHERE snapshot_id = 50000
ORDER BY created_at DESC
LIMIT 1;

\echo ' Q26: Очередь ошибок обработки для перезапуска администратором (idx_job_failed) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, snapshot_id, attempts, error_message, created_at
FROM processing_job
WHERE status = 'failed'
ORDER BY created_at DESC
LIMIT 50;

\echo ' Q27: Подсчёт зарезервированной квоты владельца проектов по тикетам (idx_ticket_project_active) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT COALESCE(SUM(t.size), 0) AS reserved_bytes
FROM ticket t
JOIN project p ON p.id = t.project_id
WHERE p.owner_id = 42
  AND t.status IN ('pending', 'uploaded')
  AND t.expires_at > now();

\echo ' Q28: Поиск просроченных активных тикетов загрузки (idx_ticket_active_expires) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, project_id, size, expires_at
FROM ticket
WHERE status IN ('pending', 'uploaded')
  AND expires_at <= now()
ORDER BY expires_at ASC
LIMIT 50;

\echo ' Q29: Очередь модерации жалоб по категории (idx_report_queue) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, project_id, file_id, reporter_id, created_at
FROM abuse_report
WHERE status = 'pending' AND reason = 'spam'
ORDER BY created_at ASC
LIMIT 20;

\echo ' Q30: Лента последних 50 событий в проекте (idx_log_project) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, file_id, user_id, action, created_at
FROM activity_log
WHERE project_id = 100
ORDER BY created_at DESC
LIMIT 50;

\echo ' Q31: История событий по конкретному файлу (idx_log_file) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, user_id, action, details, created_at
FROM activity_log
WHERE file_id = 15000
ORDER BY created_at DESC
LIMIT 50;

\echo ' Q32: Адресные уведомления пользователя (idx_log_target_users) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, project_id, file_id, action, created_at
FROM activity_log
WHERE target_user_ids @> ARRAY[42::BIGINT]
ORDER BY created_at DESC
LIMIT 50;

\echo ' Q33: Аналитика активности за последний день (idx_log_created_brin) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT action, count(*)
FROM activity_log
WHERE created_at >= now() - INTERVAL '1 day'
GROUP BY action;

\echo ' Q34: Активные сессии пользователя (idx_user_session_user) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, user_agent, ip_address, last_used_at, expires_at
FROM user_session
WHERE user_id = 42
  AND revoked_at IS NULL
  AND expires_at > now();

\echo ' Q35: Журнал последних попыток входа в панель администратора (idx_log_admin_login) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, user_id, details, created_at
FROM activity_log
WHERE action = 'admin.login'
ORDER BY created_at DESC
LIMIT 50;
