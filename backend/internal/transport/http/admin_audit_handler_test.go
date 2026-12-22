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

type stubAdminAuditService struct {
	lastFilter domainactivity.GlobalFilter
	events     []domainactivity.Event
	audits     []domainactivity.AdminLoginAudit
	err        error
}

func (s *stubAdminAuditService) ListGlobalActivity(_ context.Context, _ shared.Actor, filter domainactivity.GlobalFilter) ([]domainactivity.Event, error) {
	s.lastFilter = filter
	return s.events, s.err
}

func (s *stubAdminAuditService) ListAdminLoginAudit(_ context.Context, _ shared.Actor, _ shared.Page) ([]domainactivity.AdminLoginAudit, error) {
	return s.audits, s.err
}

func TestAdminAuditHandlerEndpoints(t *testing.T) {
	now := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	uid := int64(1)
	uname := "rootadmin"
	svc := &stubAdminAuditService{
		events: []domainactivity.Event{
			{ID: 1, UserID: &uid, ActorUsername: &uname, TargetUserIDs: []int64{}, Action: "admin.login", CreatedAt: now},
		},
		audits: []domainactivity.AdminLoginAudit{
			{ID: 1, UserID: &uid, ActorUsername: &uname, Details: json.RawMessage(`{"ip":"127.0.0.1"}`), CreatedAt: now},
		},
	}

	h := httptransport.NewAdminAuditHandler(svc)
	r := chi.NewRouter()
	r.Get("/_admin/api/activity", h.ListGlobalActivity)
	r.Get("/_admin/api/audit/admin-logins", h.ListAdminLoginAudit)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/_admin/api/activity?action=admin.login&user_id=1&project_id=2&from_time=2026-12-20T00:00:00Z&to_time=2026-12-22T00:00:00Z", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on global activity, got %d (%s)", rec.Code, rec.Body.String())
	}
	if svc.lastFilter.Action == nil || *svc.lastFilter.Action != "admin.login" || svc.lastFilter.UserID == nil || *svc.lastFilter.UserID != 1 || svc.lastFilter.ProjectID == nil || *svc.lastFilter.ProjectID != 2 {
		t.Fatalf("unexpected parsed filter: %+v", svc.lastFilter)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/_admin/api/activity?user_id=abc", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid user_id, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/_admin/api/audit/admin-logins?limit=10", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on admin login audit, got %d", rec.Code)
	}

	svc.err = shared.ErrForbidden
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/_admin/api/audit/admin-logins", nil))
	if rec.Code != http.StatusForbidden {
		t.Fatalf("expected 403 for non-admin, got %d", rec.Code)
	}
}
