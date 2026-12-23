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

var _ LocksService = (*appstorage.Service)(nil)

type mockLocksService struct {
	acquireFn      func(ctx context.Context, actor shared.Actor, fileID int64, ttl time.Duration) (domain.FileLock, error)
	releaseFn      func(ctx context.Context, actor shared.Actor, fileID int64) error
	forceReleaseFn func(ctx context.Context, actor shared.Actor, fileID int64) error
}

func (m *mockLocksService) AcquireLock(ctx context.Context, actor shared.Actor, fileID int64, ttl time.Duration) (domain.FileLock, error) {
	return m.acquireFn(ctx, actor, fileID, ttl)
}

func (m *mockLocksService) ReleaseLock(ctx context.Context, actor shared.Actor, fileID int64) error {
	return m.releaseFn(ctx, actor, fileID)
}

func (m *mockLocksService) ForceReleaseLock(ctx context.Context, actor shared.Actor, fileID int64) error {
	return m.forceReleaseFn(ctx, actor, fileID)
}

func newLocksRouter(svc LocksService) *chi.Mux {
	h := NewLocksHandler(svc)
	r := chi.NewRouter()
	r.Post("/api/files/{fileId}/lock", h.AcquireFileLock)
	r.Delete("/api/files/{fileId}/lock", h.ReleaseFileLock)
	return r
}

func TestLocksHandlerEndpoints(t *testing.T) {
	now := time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC)

	var gotTTL time.Duration
	var releaseCalled bool
	var forceCalled bool

	svc := &mockLocksService{
		acquireFn: func(_ context.Context, _ shared.Actor, fileID int64, ttl time.Duration) (domain.FileLock, error) {
			gotTTL = ttl
			if fileID == 99 {
				return domain.FileLock{}, &shared.FileLockedError{
					FileID:           fileID,
					LockedBy:         2,
					LockedByUsername: "bob",
					ExpiresAt:        now.Add(time.Hour),
				}
			}
			return domain.FileLock{
				ID:               12,
				FileID:           fileID,
				LockedBy:         1,
				LockedByUsername: "alice",
				Status:           domain.LockStatusActive,
				CreatedAt:        now,
				ExpiresAt:        now.Add(2 * time.Hour),
			}, nil
		},
		releaseFn: func(_ context.Context, _ shared.Actor, _ int64) error {
			releaseCalled = true
			return nil
		},
		forceReleaseFn: func(_ context.Context, _ shared.Actor, _ int64) error {
			forceCalled = true
			return nil
		},
	}

	router := newLocksRouter(svc)

	req := httptest.NewRequest(http.MethodPost, "/api/files/10/lock", nil)
	rec := httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || gotTTL != 0 {
		t.Fatalf("expected 200 with default TTL 0, got code=%d ttl=%v", rec.Code, gotTTL)
	}
	var lockResp FileLockResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &lockResp); err != nil {
		t.Fatalf("decode lock response: %v", err)
	}
	if lockResp.LockedByUsername != "alice" || lockResp.Status != "active" {
		t.Fatalf("unexpected lock response: %+v", lockResp)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/files/10/lock", bytes.NewBufferString(`{"ttl_seconds":3600}`))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusOK || gotTTL != time.Hour {
		t.Fatalf("expected 200 with 1h TTL, got code=%d ttl=%v", rec.Code, gotTTL)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/files/99/lock", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusLocked {
		t.Fatalf("expected 423 on foreign lock, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodPost, "/api/files/10/lock", bytes.NewBufferString(`{"ttl_seconds":-5}`))
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on negative ttl, got %d", rec.Code)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/files/10/lock", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || !releaseCalled {
		t.Fatalf("expected 204 on normal release, got code=%d called=%v", rec.Code, releaseCalled)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/files/10/lock?force=true", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusNoContent || !forceCalled {
		t.Fatalf("expected 204 on force release, got code=%d called=%v", rec.Code, forceCalled)
	}

	req = httptest.NewRequest(http.MethodDelete, "/api/files/10/lock?force=notabool", nil)
	rec = httptest.NewRecorder()
	router.ServeHTTP(rec, req)
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 on invalid force query param, got %d", rec.Code)
	}
}
