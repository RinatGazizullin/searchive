ALTER TABLE app_user
    ADD CONSTRAINT uq_app_user_settings UNIQUE (settings_id),
    ADD CONSTRAINT chk_app_user_username_non_empty CHECK (length(trim(username)) > 0);

CREATE UNIQUE INDEX uq_app_user_username_lower
    ON app_user (lower(username));

ALTER TABLE user_session
    ADD CONSTRAINT chk_user_session_expires_after_created CHECK (expires_at > created_at),
    ADD CONSTRAINT chk_user_session_last_used_after_created CHECK (last_used_at >= created_at);

ALTER TABLE quota
    ADD CONSTRAINT chk_quota_capacity_positive CHECK (capacity > 0);

CREATE UNIQUE INDEX uq_quota_base_per_user
    ON quota (user_id)
    WHERE expires_at IS NULL;

ALTER TABLE project
    ADD CONSTRAINT uq_project_owner_name UNIQUE (owner_id, name);

ALTER TABLE file_node
    ADD CONSTRAINT chk_file_node_not_self_parent CHECK (parent IS NULL OR parent <> id),
    ADD CONSTRAINT chk_file_node_name_safe CHECK (
        length(trim(name)) > 0
        AND name !~ '[/\\]'
        AND name NOT IN ('.', '..')
    ),
    ADD CONSTRAINT chk_file_node_kind_matches_type CHECK (
        (node_type = 'folder' AND file_kind IS NULL)
        OR (node_type = 'file' AND file_kind IS NOT NULL)
    );

CREATE UNIQUE INDEX uq_file_node_active_name
    ON file_node (project_id, parent, name) NULLS NOT DISTINCT
    WHERE trashed_at IS NULL;

ALTER TABLE user_tag
    ADD CONSTRAINT chk_user_tag_non_empty CHECK (length(trim(tag)) > 0);

ALTER TABLE invitation
    ADD CONSTRAINT chk_invitation_not_self CHECK (inviter_id IS NULL OR inviter_id <> invitee_id),
    ADD CONSTRAINT chk_invitation_expires_after_created CHECK (expires_at > created_at),
    ADD CONSTRAINT chk_invitation_node_role_not_admin CHECK (node_id IS NULL OR role <> 'admin');

CREATE UNIQUE INDEX uq_invitation_pending_per_target
    ON invitation (project_id, node_id, invitee_id) NULLS NOT DISTINCT
    WHERE status = 'pending';

ALTER TABLE access_request
    ADD CONSTRAINT chk_access_request_reviewed_at CHECK ((status = 'pending') = (reviewed_at IS NULL)),
    ADD CONSTRAINT chk_access_request_granted_role CHECK ((status = 'approved') = (granted_role IS NOT NULL));

CREATE UNIQUE INDEX uq_access_request_pending
    ON access_request (project_id, node_id, requester_id) NULLS NOT DISTINCT
    WHERE status = 'pending';

ALTER TABLE ownership_transfer
    ADD CONSTRAINT chk_ownership_transfer_not_self CHECK (from_user_id <> to_user_id),
    ADD CONSTRAINT chk_ownership_transfer_expires_after_created CHECK (expires_at > created_at),
    ADD CONSTRAINT chk_ownership_transfer_resolved_at CHECK ((status = 'pending') = (resolved_at IS NULL));

CREATE UNIQUE INDEX uq_ownership_transfer_pending
    ON ownership_transfer (project_id)
    WHERE status = 'pending';

ALTER TABLE blob
    ADD CONSTRAINT chk_blob_size_non_negative CHECK (size >= 0),
    ADD CONSTRAINT chk_blob_ref_count_non_negative CHECK (ref_count >= 0);

ALTER TABLE snapshot
    ADD CONSTRAINT chk_snapshot_version_positive CHECK (version > 0),
    ADD CONSTRAINT uq_snapshot_file_version UNIQUE (file_id, version);

ALTER TABLE file_lock
    ADD CONSTRAINT chk_file_lock_expires_after_created CHECK (expires_at > created_at);

CREATE UNIQUE INDEX uq_file_lock_active_per_file
    ON file_lock (file_id)
    WHERE status = 'active';

ALTER TABLE file_content
    ADD CONSTRAINT uq_file_content_snapshot UNIQUE (snapshot_id),
    ADD CONSTRAINT chk_file_content_latitude_range CHECK (latitude IS NULL OR (latitude >= -90 AND latitude <= 90)),
    ADD CONSTRAINT chk_file_content_longitude_range CHECK (longitude IS NULL OR (longitude >= -180 AND longitude <= 180));

ALTER TABLE ticket
    ADD CONSTRAINT chk_ticket_size_positive CHECK (size > 0),
    ADD CONSTRAINT chk_ticket_expires_after_created CHECK (expires_at > created_at),
    ADD CONSTRAINT chk_ticket_completed_at CHECK ((status = 'completed') = (completed_at IS NOT NULL));

ALTER TABLE processing_job
    ADD CONSTRAINT chk_processing_job_attempts CHECK (attempts >= 0 AND max_attempts > 0),
    ADD CONSTRAINT chk_processing_job_target CHECK (
        (job_type = 'process_snapshot' AND snapshot_id IS NOT NULL)
        OR (job_type = 'delete_blob' AND target_object_key IS NOT NULL)
    );

CREATE UNIQUE INDEX uq_processing_job_active_snapshot
    ON processing_job (snapshot_id)
    WHERE job_type = 'process_snapshot'
      AND status IN ('pending', 'acquired');

ALTER TABLE abuse_report
    ADD CONSTRAINT chk_abuse_report_closed_decision CHECK ((status = 'closed') = (decision IS NOT NULL)),
    ADD CONSTRAINT chk_abuse_report_dismissed_no_actions CHECK (decision <> 'dismissed' OR cardinality(resolution_actions) = 0),
    ADD CONSTRAINT chk_abuse_report_action_taken_has_actions CHECK (decision <> 'action_taken' OR cardinality(resolution_actions) > 0),
    ADD CONSTRAINT chk_abuse_report_no_warn_and_ban CHECK (NOT (resolution_actions @> ARRAY['author_warned', 'author_banned']::moderation_action[]));

CREATE UNIQUE INDEX uq_abuse_report_open_per_reporter_file
    ON abuse_report (reporter_id, file_id)
    WHERE status IN ('pending', 'reviewing')
      AND reporter_id IS NOT NULL
      AND file_id IS NOT NULL;
