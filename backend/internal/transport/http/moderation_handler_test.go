package http_test

import (
	"bytes"
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"

	appmod "github.com/RinatGazizullin/searchive/backend/internal/application/moderation"
	domainmod "github.com/RinatGazizullin/searchive/backend/internal/domain/moderation"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
)

type stubModerationService struct {
	report     domainmod.Report
	list       []domainmod.Report
	lastStatus domainmod.Status
	err        error
}

func (s *stubModerationService) CreateReport(_ context.Context, _ shared.Actor, _ appmod.CreateReportInput) (domainmod.Report, error) {
	if s.err != nil {
		return domainmod.Report{}, s.err
	}
	return s.report, nil
}

func (s *stubModerationService) ListQueue(_ context.Context, _ shared.Actor, status domainmod.Status, _ *domainmod.Reason, _ shared.Page) ([]domainmod.Report, error) {
	s.lastStatus = status
	return s.list, s.err
}

func (s *stubModerationService) ClaimReport(_ context.Context, _ shared.Actor, _ int64) (domainmod.Report, error) {
	if s.err != nil {
		return domainmod.Report{}, s.err
	}
	res := s.report
	res.Status = domainmod.StatusReviewing
	return res, nil
}

func (s *stubModerationService) ResolveReport(_ context.Context, _ shared.Actor, _ int64, input appmod.ResolveReportInput) (domainmod.Report, error) {
	if s.err != nil {
		return domainmod.Report{}, s.err
	}
	res := s.report
	res.Status = domainmod.StatusClosed
	dec := input.Decision
	res.Decision = &dec
	res.ResolutionActions = input.ResolutionActions
	return res, nil
}

func TestModerationHandlerEndpoints(t *testing.T) {
	projID := int64(7)
	svc := &stubModerationService{
		report: domainmod.Report{
			ID:                3,
			ProjectID:         &projID,
			Reason:            domainmod.ReasonSpam,
			Status:            domainmod.StatusPending,
			ResolutionActions: []domainmod.Action{},
			CreatedAt:         time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC),
		},
		list: []domainmod.Report{},
	}

	h := httptransport.NewModerationHandler(svc)
	r := chi.NewRouter()
	r.Post("/api/abuse-reports", h.CreateAbuseReport)
	r.Get("/api/moderation/reports", h.ListAbuseReportQueue)
	r.Post("/api/moderation/reports/{reportId}/claim", h.ClaimAbuseReport)
	r.Post("/api/moderation/reports/{reportId}/resolve", h.ResolveAbuseReport)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/abuse-reports", bytes.NewBufferString(`{"project_id":7,"reason":"spam"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/moderation/reports?reason=spam", nil))
	if rec.Code != http.StatusOK || svc.lastStatus != domainmod.StatusPending {
		t.Fatalf("expected 200 with default pending status, got code=%d status=%s", rec.Code, svc.lastStatus)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/moderation/reports?status=invalid", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/moderation/reports/3/claim", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on claim, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/moderation/reports/3/resolve", bytes.NewBufferString(`{"decision":"action_taken","resolution_actions":["content_removed","author_warned"]}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on resolve, got %d (%s)", rec.Code, rec.Body.String())
	}
	var resolved map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &resolved); err != nil {
		t.Fatalf("decode resolved body: %v", err)
	}
	if resolved["status"] != "closed" || resolved["decision"] != "action_taken" {
		t.Fatalf("unexpected resolved payload: %+v", resolved)
	}
}
