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

	appstorage "github.com/RinatGazizullin/searchive/backend/internal/application/storage"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

var _ FilesService = (*appstorage.Service)(nil)

type mockFilesService struct {
	listChildrenFn func(ctx context.Context, actor shared.Actor, projectID int64, parentID *int64) ([]domain.FileNode, error)
	createFolderFn func(ctx context.Context, actor shared.Actor, input appstorage.CreateFolderInput) (domain.FileNode, error)
	listTrashFn    func(ctx context.Context, actor shared.Actor, projectID int64, page shared.Page) ([]domain.FileNode, error)
	getDetailsFn   func(ctx context.Context, actor shared.Actor, nodeID int64) (domain.NodeDetails, error)
	updateNodeFn   func(ctx context.Context, actor shared.Actor, input appstorage.UpdateNodeInput) (domain.FileNode, error)
	deleteNodeFn   func(ctx context.Context, actor shared.Actor, nodeID int64) error
	trashNodeFn    func(ctx context.Context, actor shared.Actor, nodeID int64) (domain.FileNode, error)
	restoreNodeFn  func(ctx context.Context, actor shared.Actor, nodeID int64) (domain.FileNode, error)
	addTagFn       func(ctx context.Context, actor shared.Actor, nodeID int64, tag string) (domain.UserTag, error)
	removeTagFn    func(ctx context.Context, actor shared.Actor, nodeID int64, tag string) error
}

func (m *mockFilesService) ListFolderChildren(ctx context.Context, actor shared.Actor, projectID int64, parentID *int64) ([]domain.FileNode, error) {
	return m.listChildrenFn(ctx, actor, projectID, parentID)
}

func (m *mockFilesService) CreateFolder(ctx context.Context, actor shared.Actor, input appstorage.CreateFolderInput) (domain.FileNode, error) {
	return m.createFolderFn(ctx, actor, input)
}

func (m *mockFilesService) ListTrash(ctx context.Context, actor shared.Actor, projectID int64, page shared.Page) ([]domain.FileNode, error) {
	return m.listTrashFn(ctx, actor, projectID, page)
}

func (m *mockFilesService) GetNodeDetails(ctx context.Context, actor shared.Actor, nodeID int64) (domain.NodeDetails, error) {
	return m.getDetailsFn(ctx, actor, nodeID)
}

func (m *mockFilesService) UpdateNode(ctx context.Context, actor shared.Actor, input appstorage.UpdateNodeInput) (domain.FileNode, error) {
	return m.updateNodeFn(ctx, actor, input)
}

func (m *mockFilesService) DeleteNodePermanently(ctx context.Context, actor shared.Actor, nodeID int64) error {
	return m.deleteNodeFn(ctx, actor, nodeID)
}

func (m *mockFilesService) TrashNode(ctx context.Context, actor shared.Actor, nodeID int64) (domain.FileNode, error) {
	return m.trashNodeFn(ctx, actor, nodeID)
}

func (m *mockFilesService) RestoreNode(ctx context.Context, actor shared.Actor, nodeID int64) (domain.FileNode, error) {
	return m.restoreNodeFn(ctx, actor, nodeID)
}

func (m *mockFilesService) AddUserTag(ctx context.Context, actor shared.Actor, nodeID int64, tag string) (domain.UserTag, error) {
	return m.addTagFn(ctx, actor, nodeID, tag)
}

func (m *mockFilesService) RemoveUserTag(ctx context.Context, actor shared.Actor, nodeID int64, tag string) error {
	return m.removeTagFn(ctx, actor, nodeID, tag)
}

func newFilesRouter(svc FilesService) *chi.Mux {
	h := NewFilesHandler(svc)
	r := chi.NewRouter()
	r.Get("/api/projects/{projectId}/nodes", h.ListFolderChildren)
	r.Post("/api/projects/{projectId}/folders", h.CreateFolder)
	r.Get("/api/projects/{projectId}/trash", h.ListProjectTrash)
	r.Get("/api/nodes/{nodeId}", h.GetNode)
	r.Patch("/api/nodes/{nodeId}", h.UpdateNode)
	r.Delete("/api/nodes/{nodeId}", h.DeleteNodePermanently)
	r.Post("/api/nodes/{nodeId}/trash", h.TrashNode)
	r.Post("/api/nodes/{nodeId}/restore", h.RestoreNode)
	r.Post("/api/nodes/{nodeId}/tags", h.AddUserTag)
	r.Delete("/api/nodes/{nodeId}/tags/{tag}", h.RemoveUserTag)
	return r
}

func TestFilesHandlerEndpoints(t *testing.T) {
	now := time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC)
	actor := shared.Actor{UserID: 7, Username: "alice", Authenticated: true}

	var removedTag string
	var updatedInput appstorage.UpdateNodeInput

	svc := &mockFilesService{
		listChildrenFn: func(_ context.Context, _ shared.Actor, projectID int64, parentID *int64) ([]domain.FileNode, error) {
			if projectID != 10 || parentID == nil || *parentID != 20 {
				t.Fatalf("unexpected list args: project=%d parent=%v", projectID, parentID)
			}
			return nil, nil
		},
		createFolderFn: func(_ context.Context, _ shared.Actor, input appstorage.CreateFolderInput) (domain.FileNode, error) {
			return domain.FileNode{
				ID:        30,
				ProjectID: input.ProjectID,
				Name:      input.Name,
				NodeType:  domain.NodeTypeFolder,
				CreatedAt: now,
				UpdatedAt: now,
				ParentID:  input.ParentID,
			}, nil
		},
		listTrashFn: func(_ context.Context, _ shared.Actor, projectID int64, page shared.Page) ([]domain.FileNode, error) {
			if projectID != 10 || page.Limit != 10 || page.Offset != 5 {
				t.Fatalf("unexpected trash args: project=%d page=%+v", projectID, page)
			}
			return []domain.FileNode{{ID: 31, ProjectID: 10, Name: "old.txt", NodeType: domain.NodeTypeFile, TrashedAt: &now, CreatedAt: now, UpdatedAt: now}}, nil
		},
		getDetailsFn: func(_ context.Context, _ shared.Actor, nodeID int64) (domain.NodeDetails, error) {
			kind := domain.FileKindDocument
			status := domain.JobStatusDone
			return domain.NodeDetails{
				Node: domain.FileNode{
					ID:        nodeID,
					ProjectID: 10,
					Name:      "spec.pdf",
					NodeType:  domain.NodeTypeFile,
					FileKind:  &kind,
					CreatedAt: now,
					UpdatedAt: now,
				},
				Path:             "/spec.pdf",
				EffectiveRole:    shared.RoleRedactor,
				UserTags:         []domain.UserTag{{NodeID: nodeID, Tag: "draft", CreatedAt: now}},
				ProcessingStatus: &status,
			}, nil
		},
		updateNodeFn: func(_ context.Context, _ shared.Actor, input appstorage.UpdateNodeInput) (domain.FileNode, error) {
			updatedInput = input
			return domain.FileNode{ID: input.NodeID, ProjectID: 10, Name: *input.Name, NodeType: domain.NodeTypeFolder, ParentID: input.ParentID, CreatedAt: now, UpdatedAt: now}, nil
		},
		deleteNodeFn: func(_ context.Context, _ shared.Actor, nodeID int64) error {
			if nodeID != 30 {
				return shared.ErrNotFound
			}
			return nil
		},
		trashNodeFn: func(_ context.Context, _ shared.Actor, nodeID int64) (domain.FileNode, error) {
			return domain.FileNode{ID: nodeID, ProjectID: 10, Name: "Docs", NodeType: domain.NodeTypeFolder, TrashedAt: &now, CreatedAt: now, UpdatedAt: now}, nil
		},
		restoreNodeFn: func(_ context.Context, _ shared.Actor, nodeID int64) (domain.FileNode, error) {
			return domain.FileNode{ID: nodeID, ProjectID: 10, Name: "Docs", NodeType: domain.NodeTypeFolder, CreatedAt: now, UpdatedAt: now}, nil
		},
		addTagFn: func(_ context.Context, _ shared.Actor, nodeID int64, tag string) (domain.UserTag, error) {
			return domain.UserTag{NodeID: nodeID, Tag: tag, CreatedAt: now}, nil
		},
		removeTagFn: func(_ context.Context, _ shared.Actor, _ int64, tag string) error {
			removedTag = tag
			return nil
		},
	}

	router := newFilesRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/projects/10/nodes?parent_id=20", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || bytes.TrimSpace(rec.Body.Bytes())[0] != '[' {
		t.Fatalf("expected 200 empty array, got %d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/api/projects/10/folders", bytes.NewBufferString(`{"name":"Docs"}`))
	req = req.WithContext(shared.WithActor(req.Context(), actor))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on create folder, got %d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodGet, "/api/projects/10/trash?limit=10&offset=5", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on list trash, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/nodes/30", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on get node, got %d", rec.Code)
	}
	var detailsResp FileNodeDetailsResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &detailsResp); err != nil {
		t.Fatalf("decode node details: %v", err)
	}
	if detailsResp.Path != "/spec.pdf" || detailsResp.EffectiveRole != "redactor" || len(detailsResp.UserTags) != 1 {
		t.Fatalf("unexpected details response: %+v", detailsResp)
	}

	req = httptest.NewRequest(http.MethodPatch, "/api/nodes/30", bytes.NewBufferString(`{"name":"NewName","move_parent":true,"parent_id":null}`))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || !updatedInput.MoveParent || updatedInput.ParentID != nil || *updatedInput.Name != "NewName" {
		t.Fatalf("unexpected patch result: code=%d input=%+v", rec.Code, updatedInput)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/nodes/30/trash", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on trash, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/nodes/30/restore", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on restore, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/nodes/30/tags", bytes.NewBufferString(`{"tag":"q4"}`))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on add tag, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/nodes/30/tags/my%20tag", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || removedTag != "my tag" {
		t.Fatalf("expected 204 and unescaped tag 'my tag', got code=%d tag=%q", rec.Code, removedTag)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/nodes/30", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on permanent delete, got %d", rec.Code)
	}
}
