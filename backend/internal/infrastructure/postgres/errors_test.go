package postgres_test

import (
	"errors"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/infrastructure/postgres"
)

func TestMapError(t *testing.T) {
	cases := []struct {
		name   string
		in     error
		target error
	}{
		{name: "no_rows", in: pgx.ErrNoRows, target: shared.ErrNotFound},
		{name: "p0002", in: &pgconn.PgError{Code: "P0002", Message: "missing"}, target: shared.ErrNotFound},
		{name: "unique", in: &pgconn.PgError{Code: "23505", ConstraintName: "uq_name"}, target: shared.ErrConflict},
		{name: "check", in: &pgconn.PgError{Code: "23514", Message: "bad check"}, target: shared.ErrValidation},
		{name: "quota", in: &pgconn.PgError{Code: "P0001", Message: "Quota exceeded for project owner 1"}, target: shared.ErrQuotaExceeded},
		{name: "locked", in: &pgconn.PgError{Code: "P0001", Message: "File 5 is already locked by user 2"}, target: shared.ErrFileLocked},
		{name: "cycle", in: &pgconn.PgError{Code: "P0001", Message: "Cycle detected in file_node hierarchy"}, target: shared.ErrHierarchyCycle},
		{name: "trashed", in: &pgconn.PgError{Code: "P0001", Message: "Cannot lock trashed file node 9"}, target: shared.ErrFileTrashed},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got := postgres.MapError(tc.in)
			if !errors.Is(got, tc.target) {
				t.Fatalf("expected errors.Is(%v, %v)", got, tc.target)
			}
		})
	}

	t.Run("unique_constraint_details", func(t *testing.T) {
		got := postgres.MapError(&pgconn.PgError{
			Code:           "23505",
			ConstraintName: "uq_ownership_transfer_pending",
		})
		var conflictErr *shared.ConflictError
		if !errors.As(got, &conflictErr) {
			t.Fatalf("expected ConflictError, got %T (%v)", got, got)
		}
		if conflictErr.Constraint != "uq_ownership_transfer_pending" {
			t.Fatalf("unexpected constraint: %q", conflictErr.Constraint)
		}
		if conflictErr.Message == "" || conflictErr.Message == "uq_ownership_transfer_pending" {
			t.Fatalf("expected human-readable message, got %q", conflictErr.Message)
		}
	})
}

func TestValidateSchemaName(t *testing.T) {
	if err := postgres.ValidateSchemaName("searchive"); err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if err := postgres.ValidateSchemaName("searchive; DROP TABLE users"); err == nil {
		t.Fatal("expected error for unsafe schema name")
	}
}
