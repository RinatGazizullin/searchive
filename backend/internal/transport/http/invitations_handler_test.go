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

type stubInvitationService struct {
	lastSend appcollab.SendInvitationInput
	inv      domaincollab.Invitation
	list     []domaincollab.Invitation
	err      error
}

func (s *stubInvitationService) SendInvitation(_ context.Context, _ shared.Actor, input appcollab.SendInvitationInput) (domaincollab.Invitation, error) {
	s.lastSend = input
	if s.err != nil {
		return domaincollab.Invitation{}, s.err
	}
	return s.inv, nil
}

func (s *stubInvitationService) AcceptInvitation(_ context.Context, _ shared.Actor, _ int64) (domaincollab.Invitation, error) {
	if s.err != nil {
		return domaincollab.Invitation{}, s.err
	}
	res := s.inv
	res.Status = domaincollab.InvitationStatusAccepted
	return res, nil
}

func (s *stubInvitationService) DeclineInvitation(_ context.Context, _ shared.Actor, _ int64) (domaincollab.Invitation, error) {
	if s.err != nil {
		return domaincollab.Invitation{}, s.err
	}
	res := s.inv
	res.Status = domaincollab.InvitationStatusDeclined
	return res, nil
}

func (s *stubInvitationService) RevokeInvitation(_ context.Context, _ shared.Actor, _ int64) (domaincollab.Invitation, error) {
	if s.err != nil {
		return domaincollab.Invitation{}, s.err
	}
	res := s.inv
	res.Status = domaincollab.InvitationStatusRevoked
	return res, nil
}

func (s *stubInvitationService) ListIncomingInvitations(_ context.Context, _ shared.Actor, _ *domaincollab.InvitationStatus, _ shared.Page) ([]domaincollab.Invitation, error) {
	return s.list, s.err
}

func (s *stubInvitationService) ListProjectInvitations(_ context.Context, _ shared.Actor, _ int64, _ *domaincollab.InvitationStatus, _ shared.Page) ([]domaincollab.Invitation, error) {
	return s.list, s.err
}

func TestInvitationsHandlerEndpoints(t *testing.T) {
	now := time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC)
	svc := &stubInvitationService{
		inv: domaincollab.Invitation{
			ID:        11,
			ProjectID: 5,
			InviteeID: 22,
			Role:      shared.RoleRedactor,
			Status:    domaincollab.InvitationStatusPending,
			CreatedAt: now,
			ExpiresAt: now.Add(7 * 24 * time.Hour),
		},
		list: []domaincollab.Invitation{
			{ID: 11, ProjectID: 5, InviteeID: 22, Role: shared.RoleRedactor, Status: domaincollab.InvitationStatusPending, CreatedAt: now, ExpiresAt: now.Add(time.Hour)},
		},
	}

	h := httptransport.NewInvitationsHandler(svc)
	r := chi.NewRouter()
	r.Get("/api/invitations", h.ListIncomingInvitations)
	r.Get("/api/projects/{projectId}/invitations", h.ListProjectInvitations)
	r.Post("/api/projects/{projectId}/invitations", h.CreateInvitation)
	r.Post("/api/invitations/{invitationId}/accept", h.AcceptInvitation)
	r.Post("/api/invitations/{invitationId}/decline", h.DeclineInvitation)
	r.Post("/api/invitations/{invitationId}/revoke", h.RevokeInvitation)

	body := bytes.NewBufferString(`{"invitee_id":22,"role":"redactor"}`)
	req := httptest.NewRequest(http.MethodPost, "/api/projects/5/invitations", body)
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	if rec.Code != http.StatusCreated {
		t.Fatalf("expected 201, got %d (%s)", rec.Code, rec.Body.String())
	}
	if svc.lastSend.ProjectID != 5 || svc.lastSend.InviteeID != 22 || svc.lastSend.Role != shared.RoleRedactor {
		t.Fatalf("unexpected send input: %+v", svc.lastSend)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/invitations?status=pending", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 for incoming invitations, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodGet, "/api/invitations?status=bad", nil))
	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected 400 for invalid status, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/invitations/11/accept", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on accept, got %d", rec.Code)
	}
	var accepted map[string]any
	if err := json.Unmarshal(rec.Body.Bytes(), &accepted); err != nil {
		t.Fatalf("decode accept body: %v", err)
	}
	if accepted["status"] != "accepted" {
		t.Fatalf("expected accepted status, got %v", accepted["status"])
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/invitations/11/decline", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on decline, got %d", rec.Code)
	}

	rec = httptest.NewRecorder()
	r.ServeHTTP(rec, httptest.NewRequest(http.MethodPost, "/api/invitations/11/revoke", nil))
	if rec.Code != http.StatusOK {
		t.Fatalf("expected 200 on revoke, got %d", rec.Code)
	}
}
