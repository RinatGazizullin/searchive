\echo ' Q1: Лента последних 20 публичных проектов (idx_project_public) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, name, owner_id, created_at
FROM project
WHERE project_type = 'public'
ORDER BY created_at DESC
LIMIT 20;

\echo ' Q2: Входящие pending-приглашения пользователя (idx_invitation_invitee) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, project_id, inviter_id, role, created_at
FROM project_invitation
WHERE invitee_id = 42 AND status = 'pending'
ORDER BY created_at DESC;

\echo ' Q3: Просмотр корзины проекта (idx_file_node_trashed) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, name, trashed_at
FROM file_node
WHERE project_id = 100 AND trashed_at IS NOT NULL
ORDER BY trashed_at DESC;

\echo ' Q4: Поиск дубликатов снапшотов по SHA-256 хэшу (idx_snapshot_hash) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, file_id, version, size, object_key
FROM snapshot
WHERE hash = md5('shared_blob_100') || md5('shared_blob_100');

\echo ' Q5: Комментарии к конкретному файлу в хронологическом порядке (idx_comment_file) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, snapshot_id, author_id, content, created_at
FROM file_comment
WHERE file_id = 5000
ORDER BY created_at DESC;

\echo ' Q6: Полнотекстовый поиск по содержимому файлов (idx_content_search GIN) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT fc.snapshot_id, fn.name, ts_rank(fc.search_vector, plainto_tsquery('simple', 'quarterly_audit_2026')) AS rank
FROM file_content fc
JOIN snapshot s   ON s.id = fc.snapshot_id
JOIN file_node fn ON fn.id = s.file_id
WHERE fc.search_vector @@ plainto_tsquery('simple', 'quarterly_audit_2026')
ORDER BY rank DESC
LIMIT 20;

\echo ' Q7: Поиск файлов по массиву тегов (idx_content_tags GIN) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT snapshot_id, tags
FROM file_content
WHERE tags @> ARRAY['audit', 'urgent']
LIMIT 50;

\echo ' Q8: Захват следующей задачи из очереди воркером (idx_job_pending) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, snapshot_id, created_at
FROM processing_job
WHERE status = 'pending'
ORDER BY created_at ASC
LIMIT 1;

\echo ' Q9: Подсчёт зарезервированной квоты пользователя по тикетам (idx_ticket_user) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT COALESCE(SUM(size), 0) AS reserved_bytes
FROM ticket
WHERE user_id = 42
  AND status IN ('pending', 'uploaded')
  AND expires_at > now();

\echo ' Q10: Очередь модерации жалоб по категории (idx_report_queue) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, file_id, reporter_id, created_at
FROM abuse_report
WHERE status = 'pending' AND reason = 'spam'
ORDER BY created_at ASC
LIMIT 20;

\echo ' Q11: Лента последних 50 событий в проекте (idx_log_project) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT id, file_id, user_id, action, created_at
FROM activity_log
WHERE project_id = 100
ORDER BY created_at DESC
LIMIT 50;

\echo ' Q12: Аналитика активности за последний день (idx_log_created_brin) '
EXPLAIN (ANALYZE, BUFFERS)
SELECT action, count(*)
FROM activity_log
WHERE created_at >= now() - INTERVAL '1 day'
GROUP BY action;
