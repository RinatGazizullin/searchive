package http_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	domainactivity "github.com/RinatGazizullin/searchive/backend/internal/domain/activity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
)

type stubActivityService struct {
	feed   domainactivity.SyncFeed
	events []domainactivity.Event
	err    error
}

func (s *stubActivityService) GetSyncFeed(_ context.Context, _ shared.Actor, _ time.Time, _ int32) (domainactivity.SyncFeed, error) {
	return s.feed, s.err
}

func (s *stubActivityService) ListFileActivity(_ context.Context, _ shared.Actor, _ int64, _ shared.Page) ([]domainactivity.Event, error) {
	return s.events, s.err
}

func (s *stubActivityService) ListProjectActivity(_ context.Context, _ shared.Actor, _ int64, _ shared.Page) ([]domainactivity.Event, error) {
	return s.events, s.err
}

func TestActivityHandlerEndpoints(t *testing.T) {
	now := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	svc := &stubActivityService{
		feed: domainactivity.SyncFeed{
			Events: []domainactivity.Event{
				{ID: 1, Action: "snapshot.created", TargetUserIDs: []int64{4}, Details: json.RawMessage(`{"version":2}`), CreatedAt: now},
			},
			UnreadCount: 2,
			ServerTime:  now,
		},
		events: []domainactivity.Event{
			{ID: 1, Action: "file.created", TargetUserIDs: nil, CreatedAt: now},
		},
	}

	h := httptransport.NewActivityHandler(svc)
	r := chi.NewRouter()
	r.Get("/api/sync", h.GetSyncFeed)
	r.Get("/api/files/{fileId}/activity", h.ListFileActivity)
	r.Get("/api/projects/{projectId}/activity", h.ListProjectActivity)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sync", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when since is missing, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sync?since=not-a-time", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 when since is malformed, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/sync?since=2026-12-21T14:00:00Z&limit=25", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on sync, got %d (%s)", rec.Code, rec.Body.String())
	}
	var payload struct {
		Events      []map[string]any `json:"events"`
		UnreadCount int              `json:"unread_count"`
		ServerTime  string           `json:"server_time"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &payload); err != nil {
		t.Fatalf("decode sync body: %v", err)
	}
	if len(payload.Events) != 1 || payload.UnreadCount != 2 || payload.ServerTime == "" {
		t.Fatalf("unexpected sync payload: %+v", payload)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/files/10/activity", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on file activity, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/projects/5/activity", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on project activity, got %d", rec.Code)
	}
}
