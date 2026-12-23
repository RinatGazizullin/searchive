package workspace

import (
	"context"
	"errors"
	"testing"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/workspace"
)

func strPtr(s string) *string { return &s }

func TestWorkspaceProjectCRUDAndScopes(t *testing.T) {
	repo := newFakeWorkspaceRepo()
	repo.users[1] = workspace.UserStatus{ID: 1, Username: "owner"}
	repo.users[2] = workspace.UserStatus{ID: 2, Username: "admin"}
	repo.users[3] = workspace.UserStatus{ID: 3, Username: "editor"}

	rec := &fakeActivityRecorder{}
	authz := NewAuthorizationService(repo)
	svc := NewService(repo, authz, rec)
	ctx := context.Background()

	guest := shared.Actor{}
	owner := shared.Actor{UserID: 1, Username: "owner", Authenticated: true}
	admin := shared.Actor{UserID: 2, Username: "admin", Authenticated: true}
	editor := shared.Actor{UserID: 3, Username: "editor", Authenticated: true}

	if _, err := svc.CreateProject(ctx, guest, CreateProjectCommand{Name: "X"}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest CreateProject, got %v", err)
	}
	badType := workspace.ProjectType("secret")
	if _, err := svc.CreateProject(ctx, owner, CreateProjectCommand{Name: "X", ProjectType: &badType}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid project_type, got %v", err)
	}
	if _, err := svc.CreateProject(ctx, owner, CreateProjectCommand{Name: "   "}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for blank project name, got %v", err)
	}

	proj, err := svc.CreateProject(ctx, owner, CreateProjectCommand{
		Name:        "  Alpha  ",
		Description: strPtr("  Initial desc  "),
	})
	if err != nil {
		t.Fatalf("CreateProject failed: %v", err)
	}
	if proj.Name != "Alpha" || proj.ProjectType != workspace.ProjectTypePrivate || proj.Description == nil || *proj.Description != "Initial desc" {
		t.Fatalf("unexpected project: %+v", proj)
	}
	if len(rec.events) != 1 || rec.events[0].Action != "project.created" {
		t.Fatalf("expected project.created event, got %+v", rec.events)
	}

	if _, err := svc.CreateProject(ctx, owner, CreateProjectCommand{Name: "Alpha"}); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("expected ErrConflict for duplicate project name, got %v", err)
	}

	_, _ = repo.UpsertProjectMember(ctx, proj.ID, 2, shared.RoleAdmin)
	_, _ = repo.UpsertProjectMember(ctx, proj.ID, 3, shared.RoleRedactor)

	details, err := svc.GetProject(ctx, editor, proj.ID)
	if err != nil || details.EffectiveRole != shared.RoleRedactor {
		t.Fatalf("expected editor role on GetProject, got %+v err=%v", details, err)
	}

	if _, err := svc.ListProjects(ctx, guest, ProjectScopeMember, shared.Page{}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest member scope, got %v", err)
	}
	if _, err := svc.ListProjects(ctx, owner, ProjectScope("invalid"), shared.Page{}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid scope, got %v", err)
	}
	owned, err := svc.ListProjects(ctx, owner, "", shared.Page{})
	if err != nil || len(owned) != 1 || owned[0].ID != proj.ID {
		t.Fatalf("expected default owned scope to return project, got %+v err=%v", owned, err)
	}
	memberProjects, err := svc.ListProjects(ctx, editor, ProjectScopeMember, shared.Page{})
	if err != nil || len(memberProjects) != 1 || memberProjects[0].ID != proj.ID {
		t.Fatalf("expected member scope to return project, got %+v err=%v", memberProjects, err)
	}

	if _, err := svc.UpdateProject(ctx, editor, proj.ID, UpdateProjectCommand{Name: strPtr("Nope")}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for editor UpdateProject, got %v", err)
	}
	updated, err := svc.UpdateProject(ctx, admin, proj.ID, UpdateProjectCommand{
		Name:              strPtr("Alpha v2"),
		UpdateDescription: true,
		Description:       nil,
	})
	if err != nil || updated.Name != "Alpha v2" || updated.Description != nil {
		t.Fatalf("admin UpdateProject failed: %+v err=%v", updated, err)
	}

	if err := svc.DeleteProject(ctx, guest, proj.ID); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest DeleteProject, got %v", err)
	}
	if err := svc.DeleteProject(ctx, admin, proj.ID); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for admin DeleteProject, got %v", err)
	}
	if err := svc.DeleteProject(ctx, owner, proj.ID); err != nil {
		t.Fatalf("owner DeleteProject failed: %v", err)
	}
	if _, err := svc.GetProject(ctx, owner, proj.ID); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected ErrNotFound after DeleteProject, got %v", err)
	}
}

func TestWorkspaceNodeRolesAndMemberRemoval(t *testing.T) {
	repo := newFakeWorkspaceRepo()
	repo.users[1] = workspace.UserStatus{ID: 1, Username: "owner"}
	repo.users[2] = workspace.UserStatus{ID: 2, Username: "admin"}
	repo.users[3] = workspace.UserStatus{ID: 3, Username: "viewer"}
	repo.users[4] = workspace.UserStatus{ID: 4, Username: "outsider"}

	proj, _ := repo.CreateProject(context.Background(), workspace.CreateProjectInput{
		Name:        "SharedSpace",
		OwnerID:     1,
		ProjectType: workspace.ProjectTypePrivate,
	})
	_, _ = repo.UpsertProjectMember(context.Background(), proj.ID, 2, shared.RoleAdmin)
	_, _ = repo.UpsertProjectMember(context.Background(), proj.ID, 3, shared.RoleViewer)
	repo.nodes[42] = workspace.NodeSummary{ID: 42, ProjectID: proj.ID, Name: "budget.xlsx"}

	rec := &fakeActivityRecorder{}
	svc := NewService(repo, NewAuthorizationService(repo), rec)
	ctx := context.Background()

	owner := shared.Actor{UserID: 1, Authenticated: true}
	admin := shared.Actor{UserID: 2, Authenticated: true}
	viewer := shared.Actor{UserID: 3, Authenticated: true}
	outsider := shared.Actor{UserID: 4, Authenticated: true}

	if _, err := svc.UpsertNodeRole(ctx, owner, 42, 999, shared.RoleViewer); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for missing target user, got %v", err)
	}
	nr, err := svc.UpsertNodeRole(ctx, admin, 42, 4, shared.RoleRedactor)
	if err != nil || nr.RoleType != shared.RoleRedactor {
		t.Fatalf("UpsertNodeRole failed: %+v err=%v", nr, err)
	}

	if _, err := svc.ListNodeRoles(ctx, viewer, 42); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for viewer ListNodeRoles, got %v", err)
	}
	roles, err := svc.ListNodeRoles(ctx, admin, 42)
	if err != nil || len(roles) != 1 || roles[0].UserID != 4 {
		t.Fatalf("unexpected ListNodeRoles: %+v err=%v", roles, err)
	}

	sharedNodes, err := svc.ListMySharedNodes(ctx, outsider)
	if err != nil || len(sharedNodes) != 1 || sharedNodes[0].NodeID != 42 || sharedNodes[0].RoleType != shared.RoleRedactor {
		t.Fatalf("unexpected ListMySharedNodes: %+v err=%v", sharedNodes, err)
	}
	if _, err := svc.ListMySharedNodes(ctx, shared.Actor{}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest ListMySharedNodes, got %v", err)
	}

	if err := svc.DeleteNodeRole(ctx, admin, 42, 1); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden deleting owner node role, got %v", err)
	}
	if err := svc.DeleteNodeRole(ctx, admin, 42, 4); err != nil {
		t.Fatalf("DeleteNodeRole failed: %v", err)
	}
	if remaining, _ := svc.ListNodeRoles(ctx, admin, 42); len(remaining) != 0 {
		t.Fatalf("expected 0 node roles after delete, got %d", len(remaining))
	}

	if err := svc.RemoveProjectMember(ctx, admin, proj.ID, 3); err != nil {
		t.Fatalf("RemoveProjectMember failed: %v", err)
	}
	if _, err := repo.GetProjectMember(ctx, proj.ID, 3); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected viewer removed from project, got %v", err)
	}
}

func TestModeratorReadOnlyAccessToReportedPrivateResources(t *testing.T) {
	repo := newFakeWorkspaceRepo()
	repo.users[1] = workspace.UserStatus{ID: 1, Username: "owner"}
	repo.users[2] = workspace.UserStatus{ID: 2, Username: "mod"}

	reportedProj, _ := repo.CreateProject(context.Background(), workspace.CreateProjectInput{
		Name:        "ReportedPriv",
		OwnerID:     1,
		ProjectType: workspace.ProjectTypePrivate,
	})
	cleanProj, _ := repo.CreateProject(context.Background(), workspace.CreateProjectInput{
		Name:        "CleanPriv",
		OwnerID:     1,
		ProjectType: workspace.ProjectTypePrivate,
	})
	repo.nodes[10] = workspace.NodeSummary{ID: 10, ProjectID: reportedProj.ID, Name: "bad.pdf"}
	repo.nodes[20] = workspace.NodeSummary{ID: 20, ProjectID: cleanProj.ID, Name: "clean.pdf"}
	repo.reportedProjects[reportedProj.ID] = true

	authz := NewAuthorizationService(repo)
	ctx := context.Background()
	mod := shared.Actor{UserID: 2, Username: "mod", SystemRole: shared.SystemRoleModerator, Authenticated: true}
	regular := shared.Actor{UserID: 3, Username: "user", SystemRole: shared.SystemRoleUser, Authenticated: true}

	if role, err := authz.EffectiveProjectRole(ctx, mod, reportedProj.ID); err != nil || role != shared.RoleViewer {
		t.Fatalf("expected viewer role for mod on reported private project, got role=%q err=%v", role, err)
	}
	if role, err := authz.EffectiveNodeRole(ctx, mod, 10); err != nil || role != shared.RoleViewer {
		t.Fatalf("expected viewer role for mod on reported private node, got role=%q err=%v", role, err)
	}
	if _, err := authz.RequireNodeRole(ctx, mod, 10, shared.RoleRedactor); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for mod requiring write role on reported node, got %v", err)
	}
	if _, err := authz.EffectiveProjectRole(ctx, mod, cleanProj.ID); !errors.Is(err, shared.ErrAccessDeniedRequestable) {
		t.Fatalf("expected ErrAccessDeniedRequestable for mod on unreported private project, got %v", err)
	}
	if _, err := authz.EffectiveNodeRole(ctx, mod, 20); !errors.Is(err, shared.ErrAccessDeniedRequestable) {
		t.Fatalf("expected ErrAccessDeniedRequestable for mod on unreported private node, got %v", err)
	}
	if _, err := authz.EffectiveNodeRole(ctx, regular, 10); !errors.Is(err, shared.ErrAccessDeniedRequestable) {
		t.Fatalf("expected ErrAccessDeniedRequestable for regular user on reported private node, got %v", err)
	}
}
