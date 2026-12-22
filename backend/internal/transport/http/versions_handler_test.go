package http

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	appstorage "github.com/RinatGazizullin/searchive/backend/internal/application/storage"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

var _ VersionsService = (*appstorage.Service)(nil)

type mockVersionsService struct {
	listFn     func(ctx context.Context, actor shared.Actor, fileID int64) ([]domain.Snapshot, error)
	restoreFn  func(ctx context.Context, actor shared.Actor, fileID, snapshotID int64) (domain.Snapshot, error)
	downloadFn func(ctx context.Context, actor shared.Actor, fileID int64, snapshotID *int64) (application.PresignedURL, error)
	previewFn  func(ctx context.Context, actor shared.Actor, fileID int64, snapshotID *int64) (application.PresignedURL, error)
}

func (m *mockVersionsService) ListVersions(ctx context.Context, actor shared.Actor, fileID int64) ([]domain.Snapshot, error) {
	return m.listFn(ctx, actor, fileID)
}

func (m *mockVersionsService) RestoreVersion(ctx context.Context, actor shared.Actor, fileID, snapshotID int64) (domain.Snapshot, error) {
	return m.restoreFn(ctx, actor, fileID, snapshotID)
}

func (m *mockVersionsService) GetDownloadURL(ctx context.Context, actor shared.Actor, fileID int64, snapshotID *int64) (application.PresignedURL, error) {
	return m.downloadFn(ctx, actor, fileID, snapshotID)
}

func (m *mockVersionsService) GetPreviewURL(ctx context.Context, actor shared.Actor, fileID int64, snapshotID *int64) (application.PresignedURL, error) {
	return m.previewFn(ctx, actor, fileID, snapshotID)
}

func newVersionsRouter(svc VersionsService) *chi.Mux {
	h := NewVersionsHandler(svc)
	r := chi.NewRouter()
	r.Get("/api/files/{fileId}/versions", h.ListFileVersions)
	r.Post("/api/files/{fileId}/versions/{snapshotId}/restore", h.RestoreFileVersion)
	r.Get("/api/files/{fileId}/download", h.GetFileDownloadURL)
	r.Get("/api/files/{fileId}/preview", h.GetFilePreviewURL)
	return r
}

func TestVersionsHandlerEndpoints(t *testing.T) {
	now := time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC)
	previewKey := "previews/1/thumb.jpg"

	svc := &mockVersionsService{
		listFn: func(_ context.Context, _ shared.Actor, fileID int64) ([]domain.Snapshot, error) {
			return []domain.Snapshot{
				{ID: 2, FileID: fileID, BlobID: 20, Version: 2, Size: 500, PreviewObjectKey: &previewKey, ModifiedAt: now},
				{ID: 1, FileID: fileID, BlobID: 10, Version: 1, Size: 400, ModifiedAt: now.Add(-time.Hour)},
			}, nil
		},
		restoreFn: func(_ context.Context, _ shared.Actor, fileID, snapshotID int64) (domain.Snapshot, error) {
			if snapshotID == 999 {
				return domain.Snapshot{}, &shared.FileLockedError{FileID: fileID, LockedBy: 5, LockedByUsername: "alice", ExpiresAt: now.Add(time.Hour)}
			}
			return domain.Snapshot{ID: 3, FileID: fileID, BlobID: 10, Version: 3, Size: 400, ModifiedAt: now}, nil
		},
		downloadFn: func(_ context.Context, _ shared.Actor, _ int64, snapshotID *int64) (application.PresignedURL, error) {
			if snapshotID != nil && *snapshotID == 503 {
				return application.PresignedURL{}, shared.ErrStorageUnavailable
			}
			return application.PresignedURL{URL: "https://storage.local/dl", ExpiresAt: now.Add(15 * time.Minute)}, nil
		},
		previewFn: func(_ context.Context, _ shared.Actor, _ int64, snapshotID *int64) (application.PresignedURL, error) {
			if snapshotID == nil {
				return application.PresignedURL{}, shared.ErrNotFound
			}
			return application.PresignedURL{URL: "https://storage.local/pv", ExpiresAt: now.Add(15 * time.Minute)}, nil
		},
	}

	router := newVersionsRouter(svc)

	req := httptest.NewRequest(http.MethodGet, "/api/files/15/versions", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on list versions, got %d", rec.Code)
	}
	var snaps []SnapshotResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &snaps); err != nil {
		t.Fatalf("decode snapshots: %v", err)
	}
	if len(snaps) != 2 || !snaps[0].HasPreview || snaps[1].HasPreview {
		t.Fatalf("unexpected snapshots response: %+v", snaps)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/files/15/versions/1/restore", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on restore version, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/files/15/versions/999/restore", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusLocked {
		t.Fatalf("expected 423 on locked restore, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/files/15/download", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on download URL, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/files/15/download?snapshot_id=503", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusServiceUnavailable {
		t.Fatalf("expected 503 on storage unavailable, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/files/15/preview", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNotFound {
		t.Fatalf("expected 404 when preview absent, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodGet, "/api/files/15/preview?snapshot_id=2", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on preview URL, got %d", rec.Code)
	}
}
