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

	appcollab "github.com/RinatGazizullin/searchive/backend/internal/application/collaboration"
	domaincollab "github.com/RinatGazizullin/searchive/backend/internal/domain/collaboration"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	httptransport "github.com/RinatGazizullin/searchive/backend/internal/transport/http"
)

type stubAccessRequestService struct {
	req  domaincollab.AccessRequest
	list []domaincollab.AccessRequest
	err  error
}

func (s *stubAccessRequestService) CreateAccessRequest(_ context.Context, _ shared.Actor, _ appcollab.CreateAccessRequestInput) (domaincollab.AccessRequest, error) {
	if s.err != nil {
		return domaincollab.AccessRequest{}, s.err
	}
	return s.req, nil
}

func (s *stubAccessRequestService) ApproveAccessRequest(_ context.Context, _ shared.Actor, _ int64, role shared.Role) (domaincollab.AccessRequest, error) {
	if s.err != nil {
		return domaincollab.AccessRequest{}, s.err
	}
	res := s.req
	res.Status = domaincollab.RequestStatusApproved
	res.GrantedRole = &role
	return res, nil
}

func (s *stubAccessRequestService) DeclineAccessRequest(_ context.Context, _ shared.Actor, _ int64) (domaincollab.AccessRequest, error) {
	if s.err != nil {
		return domaincollab.AccessRequest{}, s.err
	}
	res := s.req
	res.Status = domaincollab.RequestStatusDeclined
	return res, nil
}

func (s *stubAccessRequestService) ListProjectAccessRequests(_ context.Context, _ shared.Actor, _ int64, _ *domaincollab.RequestStatus, _ shared.Page) ([]domaincollab.AccessRequest, error) {
	return s.list, s.err
}

func (s *stubAccessRequestService) ListMyAccessRequests(_ context.Context, _ shared.Actor, _ shared.Page) ([]domaincollab.AccessRequest, error) {
	return s.list, s.err
}

func TestRequestsHandlerEndpointsAndCooldown(t *testing.T) {
	now := time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC)
	svc := &stubAccessRequestService{
		req: domaincollab.AccessRequest{
			ID:          9,
			ProjectID:   3,
			RequesterID: 15,
			Status:      domaincollab.RequestStatusPending,
			CreatedAt:   now,
		},
		list: []domaincollab.AccessRequest{},
	}

	h := httptransport.NewRequestsHandler(svc)
	r := chi.NewRouter()
	r.Get("/api/access-requests", h.ListMyAccessRequests)
	r.Get("/api/projects/{projectId}/access-requests", h.ListProjectAccessRequests)
	r.Post("/api/projects/{projectId}/access-requests", h.CreateAccessRequest)
	r.Post("/api/access-requests/{requestId}/approve", h.ApproveAccessRequest)
	r.Post("/api/access-requests/{requestId}/decline", h.DeclineAccessRequest)

	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/projects/3/access-requests", bytes.NewBufferString(`{"message":"please grant access"}`)))
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}

	svc.err = &shared.CooldownError{RetryAfter: 3 * time.Hour, Until: now.Add(3 * time.Hour)}
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/projects/3/access-requests", bytes.NewBufferString(`{}`)))
	if rec.Code != http.StatusTooManyRequests {
		t.Fatalf("expected 429 on cooldown, got %d", rec.Code)
	}
	var errResp httptransport.ErrorResponse
	if err := json.Unmarshal(rec.Body.Bytes(), &errResp); err != nil {
		t.Fatalf("decode cooldown error: %v", err)
	}
	if errResp.Error.Code != "COOLDOWN_ACTIVE" {
		t.Fatalf("expected COOLDOWN_ACTIVE, got %q", errResp.Error.Code)
	}

	svc.err = nil
	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/access-requests/9/approve", bytes.NewBufferString(`{"granted_role":"viewer"}`)))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on approve, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/access-requests/9/decline", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on decline, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/access-requests", nil))
	if rec.Code != http.StatusOK || rec.Body.String() != "[]\n" {
		t.Fatalf("expected 200 empty json array, got %d %q", rec.Code, rec.Body.String())
	}
}
