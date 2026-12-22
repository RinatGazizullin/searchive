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

var _ UploadsService = (*appstorage.Service)(nil)

type mockUploadsService struct {
	initFn     func(ctx context.Context, actor shared.Actor, input appstorage.InitUploadInput) (appstorage.InitUploadResult, error)
	completeFn func(ctx context.Context, actor shared.Actor, input appstorage.CompleteUploadInput) (appstorage.CompleteUploadResult, error)
	cancelFn   func(ctx context.Context, actor shared.Actor, ticketID int64) error
}

func (m *mockUploadsService) InitUpload(ctx context.Context, actor shared.Actor, input appstorage.InitUploadInput) (appstorage.InitUploadResult, error) {
	return m.initFn(ctx, actor, input)
}

func (m *mockUploadsService) CompleteUpload(ctx context.Context, actor shared.Actor, input appstorage.CompleteUploadInput) (appstorage.CompleteUploadResult, error) {
	return m.completeFn(ctx, actor, input)
}

func (m *mockUploadsService) CancelUpload(ctx context.Context, actor shared.Actor, ticketID int64) error {
	return m.cancelFn(ctx, actor, ticketID)
}

func newUploadsRouter(svc UploadsService) *chi.Mux {
	h := NewUploadsHandler(svc)
	r := chi.NewRouter()
	r.Post("/api/projects/{projectId}/uploads", h.InitUpload)
	r.Post("/api/uploads/{ticketId}/complete", h.CompleteUpload)
	r.Post("/api/uploads/{ticketId}/cancel", h.CancelUpload)
	return r
}

func TestUploadsHandlerLifecycleAndErrorMapping(t *testing.T) {
	now := time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC)
	kind := domain.FileKindDocument

	svc := &mockUploadsService{
		initFn: func(_ context.Context, _ shared.Actor, input appstorage.InitUploadInput) (appstorage.InitUploadResult, error) {
			if input.Size == 999999 {
				return appstorage.InitUploadResult{}, &shared.QuotaExceededError{OwnerID: 1, Requested: 999999, Available: 100}
			}
			if input.TargetFileID != nil && *input.TargetFileID == 77 {
				return appstorage.InitUploadResult{}, &shared.FileLockedError{FileID: 77, LockedBy: 9, LockedByUsername: "bob", ExpiresAt: now.Add(time.Hour)}
			}
			return appstorage.InitUploadResult{
				TicketID:  501,
				UploadURL: "https://storage.local/put/key",
				ObjectKey: "blobs/1/key",
				ExpiresAt: now.Add(15 * time.Minute),
			}, nil
		},
		completeFn: func(_ context.Context, _ shared.Actor, input appstorage.CompleteUploadInput) (appstorage.CompleteUploadResult, error) {
			return appstorage.CompleteUploadResult{
				File:     domain.FileNode{ID: 88, ProjectID: 1, Name: "doc.pdf", NodeType: domain.NodeTypeFile, FileKind: &kind, CreatedAt: now, UpdatedAt: now},
				Snapshot: domain.Snapshot{ID: 99, FileID: 88, BlobID: 44, Version: 1, Size: 1024, ModifiedAt: now},
			}, nil
		},
		cancelFn: func(_ context.Context, _ shared.Actor, ticketID int64) error {
			if ticketID != 501 {
				return shared.ErrNotFound
			}
			return nil
		},
	}

	router := newUploadsRouter(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/projects/1/uploads", bytes.NewBufferString(`{"file_name":"doc.pdf","size":1024}`))
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on InitUpload, got %d body=%s", rec.Code, rec.Body.String())
	}
	var initResp InitUploadResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &initResp); err != nil {
		t.Fatalf("decode init response: %v", err)
	}
	if initResp.TicketID != 501 || initResp.ObjectKey != "blobs/1/key" {
		t.Fatalf("unexpected init response: %+v", initResp)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/projects/1/uploads", bytes.NewBufferString(`{"file_name":"big.bin","size":999999}`))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("expected 413 on QuotaExceededError, got %d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/api/projects/1/uploads", bytes.NewBufferString(`{"file_name":"doc.pdf","size":100,"target_file_id":77}`))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusLocked {
		t.Fatalf("expected 423 on FileLockedError, got %d body=%s", rec.Code, rec.Body.String())
	}
	var errResp ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("decode error response: %v", err)
	}
	if errResp.Error.Code != "FILE_LOCKED" || errResp.Error.Details["locked_by_username"] != "bob" {
		t.Fatalf("unexpected FILE_LOCKED body: %+v", errResp)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/uploads/501/complete", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201 on CompleteUpload with empty body, got %d body=%s", rec.Code, rec.Body.String())
	}

	req = httptest.NewRequest(http.MethodPost, "/api/uploads/501/cancel", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent {
		t.Fatalf("expected 204 on CancelUpload, got %d", rec.Code)
	}
}
