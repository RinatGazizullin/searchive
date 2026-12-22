package shared_test

import (
	"context"
	"testing"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func TestRoleHierarchyAndManagement(t *testing.T) {
	if !shared.RoleAdmin.AtLeast(shared.RoleRedactor) {
		t.Fatal("expected admin to satisfy redactor")
	}
	if shared.RoleViewer.AtLeast(shared.RoleComment) {
		t.Fatal("expected viewer not to satisfy comment")
	}
	if shared.Role("invalid").Valid() {
		t.Fatal("expected invalid role to be invalid")
	}

	if shared.RoleAdmin.CanManage(false, true, shared.RoleAdmin) {
		t.Fatal("admin must not manage project owner")
	}
	if shared.RoleAdmin.CanManage(false, false, shared.RoleAdmin) {
		t.Fatal("non-owner admin must not manage another admin (SEC-10)")
	}
	if !shared.RoleAdmin.CanManage(false, false, shared.RoleRedactor) {
		t.Fatal("admin should manage redactor")
	}
	if !shared.RoleAdmin.CanManage(true, false, shared.RoleAdmin) {
		t.Fatal("owner should manage project admin")
	}
}

func TestActorContextAndPageNormalize(t *testing.T) {
	ctx := shared.WithActor(context.Background(), shared.Actor{
		UserID:        42,
		Username:      "alice",
		SystemRole:    shared.SystemRoleModerator,
		Authenticated: true,
	})
	got := shared.ActorFromContext(ctx)
	if !got.Authenticated || got.UserID != 42 || !got.IsModeratorOrAdmin() || got.IsAdmin() {
		t.Fatalf("unexpected actor: %+v", got)
	}

	p := (shared.Page{Limit: 500, Offset: -5}).Normalize(50, 200)
	if p.Limit != 200 || p.Offset != 0 {
		t.Fatalf("unexpected normalized page: %+v", p)
	}
}
