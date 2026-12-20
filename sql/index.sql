CREATE INDEX idx_quota_user
    ON quota (user_id, expires_at)
    INCLUDE (capacity);

CREATE INDEX idx_project_public
    ON project (created_at)
    WHERE project_type = 'public';

CREATE INDEX idx_project_member_user
    ON project_member (user_id, project_id);

CREATE INDEX idx_invitation_invitee
    ON invitation (invitee_id, status, created_at);

CREATE INDEX idx_invitation_pending_expires
    ON invitation (expires_at)
    WHERE status = 'pending';

CREATE INDEX idx_access_request_project
    ON access_request (project_id, status, created_at);

CREATE INDEX idx_access_request_requester
    ON access_request (requester_id, created_at DESC);

CREATE INDEX idx_ownership_transfer_to_user
    ON ownership_transfer (to_user_id, status, created_at);

CREATE INDEX idx_ownership_transfer_pending_expires
    ON ownership_transfer (expires_at)
    WHERE status = 'pending';

CREATE INDEX idx_file_node_parent_fk
    ON file_node (parent)
    WHERE parent IS NOT NULL;

CREATE INDEX idx_file_node_trashed
    ON file_node (project_id, trashed_at)
    WHERE trashed_at IS NOT NULL;

CREATE INDEX idx_roles_in_node_user
    ON roles_in_node (user_id, node_id);

CREATE INDEX idx_user_tag_tag
    ON user_tag (tag, node_id);

CREATE INDEX idx_blob_owner_active
    ON blob (owner_id)
    INCLUDE (size)
    WHERE ref_count > 0;

CREATE INDEX idx_blob_owner_hash
    ON blob (owner_id, hash)
    WHERE hash IS NOT NULL;

CREATE INDEX idx_snapshot_blob
    ON snapshot (blob_id);

CREATE INDEX idx_file_lock_active_expires
    ON file_lock (expires_at)
    WHERE status = 'active';

CREATE INDEX idx_comment_file
    ON file_comment (file_id, created_at);

CREATE INDEX idx_comment_snapshot
    ON file_comment (snapshot_id, created_at);

CREATE INDEX idx_content_search
    ON file_content USING GIN (search_vector);

CREATE INDEX idx_content_auto_tags
    ON file_content USING GIN (auto_tags);

CREATE INDEX idx_content_taken_at
    ON file_content (taken_at)
    WHERE taken_at IS NOT NULL;

CREATE INDEX idx_job_pending
    ON processing_job (next_retry_at)
    WHERE status = 'pending';

CREATE INDEX idx_job_acquired_lease
    ON processing_job (lease_expires_at)
    WHERE status = 'acquired';

CREATE INDEX idx_job_snapshot_created
    ON processing_job (snapshot_id, created_at DESC)
    WHERE snapshot_id IS NOT NULL;

CREATE INDEX idx_job_failed
    ON processing_job (created_at DESC)
    WHERE status = 'failed';

CREATE INDEX idx_ticket_project_active
    ON ticket (project_id, expires_at)
    WHERE status IN ('pending', 'uploaded');

CREATE INDEX idx_ticket_active_expires
    ON ticket (expires_at)
    WHERE status IN ('pending', 'uploaded');

CREATE INDEX idx_report_queue
    ON abuse_report (status, reason, created_at);

CREATE INDEX idx_log_project
    ON activity_log (project_id, created_at);

CREATE INDEX idx_log_file
    ON activity_log (file_id, created_at)
    WHERE file_id IS NOT NULL;

CREATE INDEX idx_log_target_users
    ON activity_log USING GIN (target_user_ids);

CREATE INDEX idx_log_created_brin
    ON activity_log USING BRIN (created_at);

CREATE INDEX idx_user_session_user
    ON user_session (user_id, expires_at)
    WHERE revoked_at IS NULL;

CREATE INDEX idx_log_admin_login
    ON activity_log (created_at DESC)
    WHERE action = 'admin.login';
