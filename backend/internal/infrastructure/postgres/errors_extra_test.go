package postgres_test

import (
	"errors"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/infrastructure/postgres"
)

func TestMapErrorAllUniqueConstraintsAndEdgeCases(t *testing.T) {
	if postgres.MapError(nil) != nil {
		t.Fatal("expected nil for nil error")
	}

	plain := errors.New("plain error")
	if postgres.MapError(plain) != plain {
		t.Fatal("expected non-pg error to pass through unchanged")
	}

	if got := postgres.MapError(&pgconn.PgError{Code: "23503", ConstraintName: "fk_project"}); !errors.Is(got, shared.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for 23503 FK error, got %v", got)
	}
	if got := postgres.MapError(&pgconn.PgError{Code: "22P02", Message: "invalid input syntax"}); !errors.Is(got, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for 22P02, got %v", got)
	}
	if got := postgres.MapError(&pgconn.PgError{Code: "P0001", Message: "some other trigger error"}); !errors.Is(got, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for generic P0001, got %v", got)
	}

	knownConstraints := []string{
		"uq_app_user_username_lower",
		"uq_app_user_settings",
		"uq_quota_base_per_user",
		"uq_project_owner_name",
		"uq_file_node_active_name",
		"uq_invitation_pending_per_target",
		"uq_access_request_pending",
		"uq_ownership_transfer_pending",
		"uq_snapshot_file_version",
		"uq_file_lock_active_per_file",
		"uq_file_content_snapshot",
		"uq_processing_job_active_snapshot",
		"uq_abuse_report_open_per_reporter_file",
		"project_member_pkey",
		"node_role_pkey",
		"user_tag_pkey",
		"user_session_token_hash_key",
		"blob_object_key_key",
		"ticket_object_key_key",
		"some_unknown_future_constraint",
	}

	for _, cname := range knownConstraints {
		got := postgres.MapError(&pgconn.PgError{Code: "23505", ConstraintName: cname})
		var conflictErr *shared.ConflictError
		if !errors.As(got, &conflictErr) {
			t.Fatalf("constraint %q: expected *ConflictError, got %T (%v)", cname, got, got)
		}
		if !errors.Is(got, shared.ErrConflict) {
			t.Fatalf("constraint %q: expected errors.Is(ErrConflict)", cname)
		}
		if strings.TrimSpace(conflictErr.Message) == "" || strings.Contains(conflictErr.Message, cname) {
			t.Fatalf("constraint %q: expected human-readable message without raw constraint name, got %q", cname, conflictErr.Message)
		}
	}
}
