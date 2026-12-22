package migrations

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"testing/fstest"

	"github.com/pressly/goose/v3"

	sqlschema "github.com/RinatGazizullin/searchive/sql"
)

var FS fs.FS = fstest.MapFS{}

func init() {
	goose.AddNamedMigrationContext("1_schema.go", upSchema, downSchema)
}

func upSchema(ctx context.Context, tx *sql.Tx) error {
	for _, name := range sqlschema.OrderedFiles {
		raw, err := sqlschema.FS.ReadFile(name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		if _, err := tx.ExecContext(ctx, string(raw)); err != nil {
			return fmt.Errorf("execute %s: %w", name, err)
		}
	}
	return nil
}

func downSchema(ctx context.Context, tx *sql.Tx) error {
	const dropSQL = `
DROP TABLE IF EXISTS
    activity_log,
    abuse_report,
    processing_job,
    ticket,
    upload_ticket,
    file_content,
    file_comment,
    file_lock,
    snapshot,
    blob,
    ownership_transfer,
    access_request,
    invitation,
    user_tag,
    roles_in_node,
    file_node,
    project_member,
    project,
    quota,
    user_session,
    app_user,
    settings
CASCADE;

DROP FUNCTION IF EXISTS
    get_user_quota_summary(BIGINT),
    get_effective_project_role(BIGINT, BIGINT),
    get_effective_node_role(BIGINT, BIGINT),
    get_file_path(BIGINT),
    is_node_or_ancestor_trashed(BIGINT),
    acquire_file_lock(BIGINT, BIGINT, INTERVAL),
    build_file_search_vector(TEXT, TEXT[], TEXT[], TEXT, TEXT),
    rebuild_file_search_vector(BIGINT),
    search_files(BIGINT, TEXT, file_kind, TIMESTAMPTZ, TIMESTAMPTZ, TEXT[], INT),
    search_files(BIGINT, TEXT, file_kind, TIMESTAMPTZ, TIMESTAMPTZ, TEXT[], INT, BOOLEAN),
    acquire_next_processing_job(INTERVAL),
    get_user_sync_feed(BIGINT, TIMESTAMPTZ, INT),
    expire_stale_records(),
    purge_expired_trash(INT),
    trg_app_user_init_settings(),
    trg_file_node_check_cycle(),
    trg_file_node_check_hierarchy(),
    trg_file_node_sync_audit(),
    trg_check_node_belongs_to_project(),
    trg_check_upload_ticket_quota(),
    trg_ticket_check_quota(),
    trg_ticket_check_nodes(),
    trg_snapshot_before_insert(),
    trg_snapshot_after_insert(),
    trg_snapshot_sync_blob_ref(),
    trg_snapshot_auto_version_and_refcount(),
    trg_blob_cleanup_on_zero_refcount(),
    trg_file_node_delete_cleanup(),
    trg_file_lock_check_trashed(),
    trg_file_comment_sync_file_id(),
    trg_abuse_report_check_refs(),
    trg_abuse_report_timestamps()
CASCADE;

DROP TYPE IF EXISTS
    job_status,
    job_type,
    upload_status,
    moderation_action,
    report_decision,
    abuse_report_status,
    reason_type,
    lock_status,
    file_kind,
    node_type,
    project_type,
    transfer_status,
    request_status,
    invitation_status,
    role_type,
    system_role_type,
    palette_type,
    theme_type
CASCADE;
`
	_, err := tx.ExecContext(ctx, dropSQL)
	return err
}
