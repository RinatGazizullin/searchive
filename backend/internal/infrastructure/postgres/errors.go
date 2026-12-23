package postgres

import (
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func MapError(err error) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return shared.ErrNotFound
	}

	var pgErr *pgconn.PgError
	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case "P0002":
		return fmt.Errorf("%w: %s", shared.ErrNotFound, pgErr.Message)
	case "23505":
		return mapUniqueViolation(pgErr.ConstraintName)
	case "23503":
		return fmt.Errorf("%w: %s", shared.ErrNotFound, pgErr.ConstraintName)
	case "23514", "22P02":
		return &shared.ValidationError{Message: pgErr.Message}
	case "P0001":
		msg := strings.ToLower(pgErr.Message)
		switch {
		case strings.Contains(msg, "quota exceeded"):
			return fmt.Errorf("%w: %s", shared.ErrQuotaExceeded, pgErr.Message)
		case strings.Contains(msg, "already locked"):
			return fmt.Errorf("%w: %s", shared.ErrFileLocked, pgErr.Message)
		case strings.Contains(msg, "cycle detected"):
			return fmt.Errorf("%w: %s", shared.ErrHierarchyCycle, pgErr.Message)
		case strings.Contains(msg, "trashed"):
			return fmt.Errorf("%w: %s", shared.ErrFileTrashed, pgErr.Message)
		default:
			return &shared.ValidationError{Message: pgErr.Message}
		}
	default:
		return err
	}
}

var uniqueConstraintMessages = map[string]string{
	"uq_app_user_username_lower":              "username is already taken",
	"uq_app_user_settings":                    "user settings record is already assigned",
	"uq_quota_base_per_user":                  "base storage quota already exists for this user",
	"uq_project_owner_name":                   "a project with this name already exists",
	"uq_file_node_active_name":                "a file or folder with this name already exists in this folder",
	"uq_invitation_pending_per_target":        "a pending invitation for this user already exists",
	"uq_access_request_pending":               "a pending access request already exists",
	"uq_ownership_transfer_pending":           "a pending ownership transfer already exists for this project",
	"uq_snapshot_file_version":                "this file version already exists",
	"uq_file_lock_active_per_file":            "this file is already locked",
	"uq_file_content_snapshot":                "content index already exists for this file version",
	"uq_processing_job_active_snapshot":       "a processing job is already active for this file version",
	"uq_abuse_report_open_per_reporter_file":  "an open abuse report for this file already exists",
	"project_member_pkey":                     "user is already a member of this project",
	"node_role_pkey":                          "user already has a role on this item",
	"user_tag_pkey":                           "tag is already attached to this file",
	"user_session_token_hash_key":             "session token conflict, please try again",
	"blob_object_key_key":                     "storage object key conflict, please try again",
	"ticket_object_key_key":                   "upload object key conflict, please try again",
}

func mapUniqueViolation(constraintName string) error {
	name := strings.ToLower(strings.TrimSpace(constraintName))
	msg, ok := uniqueConstraintMessages[name]
	if !ok {
		msg = "resource already exists or conflicts with current state"
	}
	return &shared.ConflictError{
		Constraint: constraintName,
		Message:    msg,
	}
}
