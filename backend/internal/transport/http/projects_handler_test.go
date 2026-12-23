package http

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	appworkspace "github.com/RinatGazizullin/searchive/backend/internal/application/workspace"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/workspace"
	"github.com/RinatGazizullin/searchive/backend/internal/transport/http/middleware"
)

type stubProjectService struct {
	now time.Time
}

var (
	_ ProjectService           = (*appworkspace.Service)(nil)
	_ OwnershipTransferService = (*appworkspace.ProjectTransferService)(nil)
)

func (s *stubProjectService) ListProjects(_ context.Context, actor shared.Actor, scope appworkspace.ProjectScope, _ shared.Page) ([]workspace.ProjectListItem, error) {
	if scope == appworkspace.ProjectScopePublic {
		owner := "alice"
		return []workspace.ProjectListItem{{
			Project: workspace.Project{
				ID:          1,
				Name:        "PublicDocs",
				OwnerID:     1,
				CreatedAt:   s.now,
				ProjectType: workspace.ProjectTypePublic,
			},
			OwnerUsername: &owner,
		}}, nil
	}
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	return []workspace.ProjectListItem{}, nil
}

func (s *stubProjectService) CreateProject(_ context.Context, actor shared.Actor, cmd appworkspace.CreateProjectCommand) (workspace.Project, error) {
	return workspace.Project{
		ID:          2,
		Name:        cmd.Name,
		Description: cmd.Description,
		OwnerID:     actor.UserID,
		CreatedAt:   s.now,
		ProjectType: workspace.ProjectTypePrivate,
	}, nil
}

func (s *stubProjectService) GetProject(_ context.Context, actor shared.Actor, projectID int64) (workspace.ProjectDetails, error) {
	if projectID == 99 && actor.Authenticated {
		return workspace.ProjectDetails{}, shared.ErrAccessDeniedRequestable
	}
	return workspace.ProjectDetails{
		Project: workspace.Project{
			ID:          projectID,
			Name:        "PublicDocs",
			OwnerID:     1,
			CreatedAt:   s.now,
			ProjectType: workspace.ProjectTypePublic,
		},
		EffectiveRole: shared.RoleViewer,
	}, nil
}

func (s *stubProjectService) UpdateProject(_ context.Context, actor shared.Actor, projectID int64, cmd appworkspace.UpdateProjectCommand) (workspace.Project, error) {
	name := "Updated"
	if cmd.Name != nil {
		name = *cmd.Name
	}
	return workspace.Project{
		ID:          projectID,
		Name:        name,
		OwnerID:     actor.UserID,
		CreatedAt:   s.now,
		ProjectType: workspace.ProjectTypePrivate,
	}, nil
}

func (s *stubProjectService) DeleteProject(_ context.Context, _ shared.Actor, _ int64) error {
	return nil
}

func (s *stubProjectService) ListProjectMembers(_ context.Context, _ shared.Actor, projectID int64) ([]workspace.ProjectMember, error) {
	return []workspace.ProjectMember{{
		ProjectID: projectID,
		UserID:    2,
		Username:  "bob",
		RoleType:  shared.RoleRedactor,
		JoinedAt:  s.now,
	}}, nil
}

func (s *stubProjectService) UpdateProjectMemberRole(_ context.Context, _ shared.Actor, projectID, targetUserID int64, newRole shared.Role) (workspace.ProjectMember, error) {
	if targetUserID == 1 {
		return workspace.ProjectMember{}, shared.ErrForbidden
	}
	return workspace.ProjectMember{
		ProjectID: projectID,
		UserID:    targetUserID,
		Username:  "bob",
		RoleType:  newRole,
		JoinedAt:  s.now,
	}, nil
}

func (s *stubProjectService) RemoveProjectMember(_ context.Context, _ shared.Actor, _, _ int64) error {
	return nil
}

func (s *stubProjectService) ListNodeRoles(_ context.Context, _ shared.Actor, nodeID int64) ([]workspace.NodeRole, error) {
	return []workspace.NodeRole{{
		NodeID:   nodeID,
		UserID:   2,
		Username: "bob",
		RoleType: shared.RoleViewer,
		JoinedAt: s.now,
	}}, nil
}

func (s *stubProjectService) ListMySharedNodes(_ context.Context, actor shared.Actor) ([]workspace.SharedNode, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	return []workspace.SharedNode{{
		NodeID:        10,
		ProjectID:     1,
		ProjectName:   "Alpha",
		OwnerUsername: "alice",
		NodeName:      "spec.pdf",
		NodeType:      "file",
		RoleType:      shared.RoleViewer,
		JoinedAt:      s.now,
	}}, nil
}

func (s *stubProjectService) UpsertNodeRole(_ context.Context, _ shared.Actor, nodeID, targetUserID int64, role shared.Role) (workspace.NodeRole, error) {
	return workspace.NodeRole{
		NodeID:   nodeID,
		UserID:   targetUserID,
		Username: "bob",
		RoleType: role,
		JoinedAt: s.now,
	}, nil
}

func (s *stubProjectService) DeleteNodeRole(_ context.Context, _ shared.Actor, _, _ int64) error {
	return nil
}

type stubTransferService struct {
	now time.Time
}

func (s *stubTransferService) ListIncoming(_ context.Context, actor shared.Actor, _ *workspace.TransferStatus) ([]workspace.OwnershipTransfer, error) {
	return []workspace.OwnershipTransfer{{
		ID:         1,
		ProjectID:  1,
		FromUserID: 1,
		ToUserID:   actor.UserID,
		Status:     workspace.TransferStatusPending,
		CreatedAt:  s.now,
		ExpiresAt:  s.now.Add(24 * time.Hour),
	}}, nil
}

func (s *stubTransferService) Create(_ context.Context, actor shared.Actor, projectID, toUserID int64) (workspace.OwnershipTransfer, error) {
	return workspace.OwnershipTransfer{
		ID:         1,
		ProjectID:  projectID,
		FromUserID: actor.UserID,
		ToUserID:   toUserID,
		Status:     workspace.TransferStatusPending,
		CreatedAt:  s.now,
		ExpiresAt:  s.now.Add(24 * time.Hour),
	}, nil
}

func (s *stubTransferService) Accept(_ context.Context, actor shared.Actor, transferID int64) (workspace.OwnershipTransfer, error) {
	if transferID == 413 {
		return workspace.OwnershipTransfer{}, &shared.QuotaExceededError{
			OwnerID:   actor.UserID,
			Requested: 1000,
			Available: 500,
		}
	}
	resolved := s.now
	return workspace.OwnershipTransfer{
		ID:         transferID,
		ProjectID:  1,
		FromUserID: 1,
		ToUserID:   actor.UserID,
		Status:     workspace.TransferStatusAccepted,
		CreatedAt:  s.now,
		ExpiresAt:  s.now.Add(24 * time.Hour),
		ResolvedAt: &resolved,
	}, nil
}

func (s *stubTransferService) Decline(_ context.Context, actor shared.Actor, transferID int64) (workspace.OwnershipTransfer, error) {
	resolved := s.now
	return workspace.OwnershipTransfer{
		ID:         transferID,
		ProjectID:  1,
		FromUserID: 1,
		ToUserID:   actor.UserID,
		Status:     workspace.TransferStatusDeclined,
		CreatedAt:  s.now,
		ExpiresAt:  s.now.Add(24 * time.Hour),
		ResolvedAt: &resolved,
	}, nil
}

func (s *stubTransferService) Revoke(_ context.Context, actor shared.Actor, transferID int64) (workspace.OwnershipTransfer, error) {
	resolved := s.now
	return workspace.OwnershipTransfer{
		ID:         transferID,
		ProjectID:  1,
		FromUserID: actor.UserID,
		ToUserID:   2,
		Status:     workspace.TransferStatusRevoked,
		CreatedAt:  s.now,
		ExpiresAt:  s.now.Add(24 * time.Hour),
		ResolvedAt: &resolved,
	}, nil
}

func TestProjectsHandlerRoutesAndErrorCodes(t *testing.T) {
	now := time.Now().UTC().Truncate(time.Second)
	auth := mapSessionAuth{
		"user-tok": {UserID: 2, Username: "bob", SystemRole: shared.SystemRoleUser, Authenticated: true},
	}

	r := chi.NewRouter()
	NewProjectsHandler(&stubProjectService{now: now}, &stubTransferService{now: now}).RegisterRoutes(
		r,
		middleware.OptionalAuth(auth),
		middleware.RequireAuth(auth),
	)

	recGuestPub := httptest.NewRecorder()
	r.ServeHTTP(recGuestPub, httptest.NewRequest(http.MethodGet, "/api/projects?scope=public", nil))
	if recGuestPub.Code != http.StatusOK {
		t.Fatalf("expected 200 guest public projects, got %d", recGuestPub.Code)
	}

	recGuestOwned := httptest.NewRecorder()
	r.ServeHTTP(recGuestOwned, httptest.NewRequest(http.MethodGet, "/api/projects?scope=owned", nil))
	if recGuestOwned.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401 guest owned projects, got %d", recGuestOwned.Code)
	}

	reqPriv := httptest.NewRequest(http.MethodGet, "/api/projects/99", nil)
	reqPriv.Header.Set("Authorization", "Bearer user-tok")
	recPriv := httptest.NewRecorder()
	r.ServeHTTP(recPriv, reqPriv)
	if recPriv.Code != http.StatusForbidden {
		t.Fatalf("expected 403 ACCESS_DENIED_REQUESTABLE, got %d", recPriv.Code)
	}
	var errResp ErrorResponse
	if err := json.Unmarshal(recPriv.Body.Bytes(), &errResp); err != nil || errResp.Error.Code != "ACCESS_DENIED_REQUESTABLE" {
		t.Fatalf("expected ACCESS_DENIED_REQUESTABLE code, got %s", recPriv.Body.String())
	}

	reqCreate := httptest.NewRequest(http.MethodPost, "/api/projects", bytes.NewBufferString(`{"name":"Alpha"}`))
	reqCreate.Header.Set("Authorization", "Bearer user-tok")
	recCreate := httptest.NewRecorder()
	r.ServeHTTP(recCreate, reqCreate)
	if recCreate.Code != http.StatusCreated {
		t.Fatalf("expected 201 create project, got %d", recCreate.Code)
	}

	reqSec10 := httptest.NewRequest(http.MethodPatch, "/api/projects/1/members/1", bytes.NewBufferString(`{"role_type":"viewer"}`))
	reqSec10.Header.Set("Authorization", "Bearer user-tok")
	recSec10 := httptest.NewRecorder()
	r.ServeHTTP(recSec10, reqSec10)
	if recSec10.Code != http.StatusForbidden {
		t.Fatalf("expected 403 SEC-10 member update, got %d", recSec10.Code)
	}

	reqNodeRole := httptest.NewRequest(http.MethodPut, "/api/nodes/10/roles/2", bytes.NewBufferString(`{"role_type":"comment"}`))
	reqNodeRole.Header.Set("Authorization", "Bearer user-tok")
	recNodeRole := httptest.NewRecorder()
	r.ServeHTTP(recNodeRole, reqNodeRole)
	if recNodeRole.Code != http.StatusOK {
		t.Fatalf("expected 200 upsert node role, got %d", recNodeRole.Code)
	}

	reqSharedNodes := httptest.NewRequest(http.MethodGet, "/api/shared-nodes", nil)
	reqSharedNodes.Header.Set("Authorization", "Bearer user-tok")
	recSharedNodes := httptest.NewRecorder()
	r.ServeHTTP(recSharedNodes, reqSharedNodes)
	if recSharedNodes.Code != http.StatusOK {
		t.Fatalf("expected 200 list shared nodes, got %d", recSharedNodes.Code)
	}

	reqTransferQuota := httptest.NewRequest(http.MethodPost, "/api/ownership-transfers/413/accept", nil)
	reqTransferQuota.Header.Set("Authorization", "Bearer user-tok")
	recTransferQuota := httptest.NewRecorder()
	r.ServeHTTP(recTransferQuota, reqTransferQuota)
	if recTransferQuota.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 QUOTA_EXCEEDED on accept, got %d", recTransferQuota.Code)
	}

	reqTransferOK := httptest.NewRequest(http.MethodPost, "/api/ownership-transfers/1/accept", nil)
	reqTransferOK.Header.Set("Authorization", "Bearer user-tok")
	recTransferOK := httptest.NewRecorder()
	r.ServeHTTP(recTransferOK, reqTransferOK)
	if recTransferOK.Code != http.StatusOK {
		t.Fatalf("expected 200 accept transfer, got %d", recTransferOK.Code)
	}
}
