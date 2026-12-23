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

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	appidentity "github.com/RinatGazizullin/searchive/backend/internal/application/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/identity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/transport/http/middleware"
)

type stubQuotaService struct {
	deletedID int64
}

func (s *stubQuotaService) GetMyQuota(_ context.Context, _ shared.Actor) (application.QuotaSummary, error) {
	return application.QuotaSummary{
		TotalCapacity:  2000,
		UsedBytes:      500,
		ReservedBytes:  100,
		AvailableBytes: 1400,
	}, nil
}

func (s *stubQuotaService) ListMyQuotas(_ context.Context, actor shared.Actor) ([]identity.Quota, error) {
	exp := time.Now().UTC().Add(24 * time.Hour)
	return []identity.Quota{
		{ID: 1, UserID: actor.UserID, Capacity: 1500},
		{ID: 2, UserID: actor.UserID, Capacity: 500, ExpiresAt: &exp},
	}, nil
}

func (s *stubQuotaService) GambleSlot(_ context.Context, _ shared.Actor) (appidentity.GambleSlotResult, error) {
	return appidentity.GambleSlotResult{
		Reels:            [3]int{4, 4, 4},
		Outcome:          "win",
		Won:              true,
		Multiplier:       2.0,
		PreviousCapacity: 2000,
		NewCapacity:      4000,
		Summary:          application.QuotaSummary{TotalCapacity: 4000, UsedBytes: 500, AvailableBytes: 3500},
	}, nil
}

func (s *stubQuotaService) GambleRoulette(_ context.Context, _ shared.Actor, _ []int) (appidentity.GambleRouletteResult, error) {
	return appidentity.GambleRouletteResult{Ball: 0, Hit: false, Banned: false}, nil
}

func (s *stubQuotaService) AdminListUserQuotas(_ context.Context, _ shared.Actor, userID int64) (appidentity.AdminUserQuotasResult, error) {
	return appidentity.AdminUserQuotasResult{
		Summary: application.QuotaSummary{TotalCapacity: 2000, UsedBytes: 500, AvailableBytes: 1500},
		Quotas:  []identity.Quota{{ID: 1, UserID: userID, Capacity: 2000}},
	}, nil
}

func (s *stubQuotaService) AdminSetBaseQuota(_ context.Context, _ shared.Actor, userID int64, capacity int64) (appidentity.AdminQuotaUpdateResult, error) {
	return appidentity.AdminQuotaUpdateResult{
		Quota:     identity.Quota{ID: 1, UserID: userID, Capacity: capacity},
		Summary:   application.QuotaSummary{TotalCapacity: capacity, UsedBytes: 500, AvailableBytes: 0},
		OverQuota: capacity < 500,
	}, nil
}

func (s *stubQuotaService) AdminAddTemporaryQuota(_ context.Context, _ shared.Actor, userID int64, capacity int64, expiresAt time.Time) (identity.Quota, error) {
	exp := expiresAt
	return identity.Quota{ID: 2, UserID: userID, Capacity: capacity, ExpiresAt: &exp}, nil
}

func (s *stubQuotaService) AdminDeleteQuota(_ context.Context, _ shared.Actor, quotaID int64) error {
	s.deletedID = quotaID
	return nil
}

func TestQuotaHandlerRoutes(t *testing.T) {
	svc := &stubQuotaService{}
	auth := mapSessionAuth{
		"user-tok":  {UserID: 1, Username: "alice", SystemRole: shared.SystemRoleUser, Authenticated: true},
		"admin-tok": {UserID: 9, Username: "root", SystemRole: shared.SystemRoleAdmin, Authenticated: true},
	}

	r := chi.NewRouter()
	NewQuotaHandler(svc).RegisterRoutes(
		r,
		middleware.RequireAuth(auth),
		middleware.RequireSystemRole(shared.SystemRoleAdmin),
	)

	reqMy := httptest.NewRequest(http.MethodGet, "/api/me/quota", nil)
	reqMy.Header.Set("Authorization", "Bearer user-tok")
	recMy := httptest.NewRecorder()
	r.ServeHTTP(recMy, reqMy)
	if recMy.Code != http.StatusOK {
		t.Fatalf("expected 200 /api/me/quota, got %d", recMy.Code)
	}
	var myResp myQuotaResponseDTO
	if err := json.Unmarshal(recMy.Body.Bytes(), &myResp); err != nil || len(myResp.Quotas) != 2 {
		t.Fatalf("expected 2 quotas in /api/me/quota response, got %s", recMy.Body.String())
	}

	reqBase := httptest.NewRequest(http.MethodPut, "/_admin/api/users/1/quotas/base", bytes.NewBufferString(`{"capacity":200}`))
	reqBase.Header.Set("Authorization", "Bearer admin-tok")
	recBase := httptest.NewRecorder()
	r.ServeHTTP(recBase, reqBase)
	if recBase.Code != http.StatusOK {
		t.Fatalf("expected 200 set base quota, got %d", recBase.Code)
	}
	var baseResp adminQuotaUpdateResponseDTO
	if err := json.Unmarshal(recBase.Body.Bytes(), &baseResp); err != nil || !baseResp.OverQuota {
		t.Fatalf("expected over_quota=true, got %s", recBase.Body.String())
	}

	future := time.Now().UTC().Add(48 * time.Hour).Format(time.RFC3339)
	reqTemp := httptest.NewRequest(http.MethodPost, "/_admin/api/users/1/quotas/temporary", bytes.NewBufferString(`{"capacity":1024,"expires_at":"`+future+`"}`))
	reqTemp.Header.Set("Authorization", "Bearer admin-tok")
	recTemp := httptest.NewRecorder()
	r.ServeHTTP(recTemp, reqTemp)
	if recTemp.Code != http.StatusCreated {
		t.Fatalf("expected 201 temporary quota, got %d body=%s", recTemp.Code, recTemp.Body.String())
	}

	reqDel := httptest.NewRequest(http.MethodDelete, "/_admin/api/quotas/2", nil)
	reqDel.Header.Set("Authorization", "Bearer admin-tok")
	recDel := httptest.NewRecorder()
	r.ServeHTTP(recDel, reqDel)
	if recDel.Code != http.StatusNoContent || svc.deletedID != 2 {
		t.Fatalf("expected 204 delete quota 2, got %d id=%d", recDel.Code, svc.deletedID)
	}
}
