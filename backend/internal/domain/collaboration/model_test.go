package collaboration_test

import (
	"errors"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/collaboration"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func TestInvitationStatusAndCanRespond(t *testing.T) {
	if !collaboration.InvitationStatusPending.Valid() {
		t.Fatal("expected pending status to be valid")
	}
	if collaboration.InvitationStatus("unknown").Valid() {
		t.Fatal("expected unknown status to be invalid")
	}

	now := time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC)
	active := collaboration.Invitation{
		Status:    collaboration.InvitationStatusPending,
		ExpiresAt: now.Add(time.Hour),
	}
	if !active.CanRespond(now) {
		t.Fatal("expected active pending invitation to be respondable")
	}

	expired := collaboration.Invitation{
		Status:    collaboration.InvitationStatusPending,
		ExpiresAt: now.Add(-time.Second),
	}
	if expired.CanRespond(now) {
		t.Fatal("expected expired invitation not to be respondable")
	}

	accepted := collaboration.Invitation{
		Status:    collaboration.InvitationStatusAccepted,
		ExpiresAt: now.Add(time.Hour),
	}
	if accepted.CanRespond(now) {
		t.Fatal("expected accepted invitation not to be respondable")
	}
}

func TestRequestStatusAndRoleValidation(t *testing.T) {
	if !collaboration.RequestStatusApproved.Valid() {
		t.Fatal("expected approved request status to be valid")
	}
	if collaboration.RequestStatus("bad").Valid() {
		t.Fatal("expected bad request status to be invalid")
	}

	nodeID := int64(10)
	if err := collaboration.ValidateRoleForTarget(shared.RoleAdmin, nil, "role"); err != nil {
		t.Fatalf("expected admin role on project to be valid, got %v", err)
	}
	if err := collaboration.ValidateRoleForTarget(shared.RoleAdmin, &nodeID, "role"); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for admin role on node, got %v", err)
	}
	if err := collaboration.ValidateRoleForTarget(shared.RoleRedactor, &nodeID, "role"); err != nil {
		t.Fatalf("expected redactor role on node to be valid, got %v", err)
	}
	if err := collaboration.ValidateRoleForTarget(shared.Role("invalid"), nil, "role"); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for invalid role, got %v", err)
	}
}
