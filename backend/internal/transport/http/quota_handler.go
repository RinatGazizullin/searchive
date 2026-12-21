package http

import (
	"context"
	"net/http"
	"time"

	"github.com/go-chi/chi/v5"

	"github.com/ProtosKey/searchive/backend/internal/application"
	appidentity "github.com/ProtosKey/searchive/backend/internal/application/identity"
	"github.com/ProtosKey/searchive/backend/internal/domain/identity"
	"github.com/ProtosKey/searchive/backend/internal/domain/shared"
)

type QuotaService interface {
	GetMyQuota(ctx context.Context, actor shared.Actor) (application.QuotaSummary, error)
	AdminListUserQuotas(ctx context.Context, actor shared.Actor, targetUserID int64) (appidentity.AdminUserQuotasResult, error)
	AdminSetBaseQuota(ctx context.Context, actor shared.Actor, targetUserID int64, capacity int64) (appidentity.AdminQuotaUpdateResult, error)
	AdminAddTemporaryQuota(ctx context.Context, actor shared.Actor, targetUserID int64, capacity int64, expiresAt time.Time) (identity.Quota, error)
	AdminDeleteQuota(ctx context.Context, actor shared.Actor, quotaID int64) error
}

type QuotaHandler struct {
	svc QuotaService
}

func NewQuotaHandler(svc QuotaService) *QuotaHandler {
	return &QuotaHandler{svc: svc}
}

func (h *QuotaHandler) RegisterRoutes(
	r chi.Router,
	requireAuth func(http.Handler) http.Handler,
	requireAdmin func(http.Handler) http.Handler,
) {
	r.With(requireAuth).Get("/api/me/quota", h.GetMyQuota)

	r.Group(func(ar chi.Router) {
		ar.Use(requireAuth, requireAdmin)
		ar.Get("/_admin/api/users/{userId}/quotas", h.AdminListUserQuotas)
		ar.Put("/_admin/api/users/{userId}/quotas/base", h.AdminSetBaseQuota)
		ar.Post("/_admin/api/users/{userId}/quotas/temporary", h.AdminAddTemporaryQuota)
		ar.Delete("/_admin/api/quotas/{quotaId}", h.AdminDeleteQuota)
	})
}

type quotaDTO struct {
	ID        int64   `json:"id"`
	UserID    int64   `json:"user_id"`
	Capacity  int64   `json:"capacity"`
	ExpiresAt *string `json:"expires_at"`
}

type quotaSummaryDTO struct {
	TotalCapacity  int64 `json:"total_capacity"`
	UsedBytes      int64 `json:"used_bytes"`
	ReservedBytes  int64 `json:"reserved_bytes"`
	AvailableBytes int64 `json:"available_bytes"`
}

type adminUserQuotasResponseDTO struct {
	Summary quotaSummaryDTO `json:"summary"`
	Quotas  []quotaDTO      `json:"quotas"`
}

type adminQuotaUpdateResponseDTO struct {
	Quota     quotaDTO        `json:"quota"`
	Summary   quotaSummaryDTO `json:"summary"`
	OverQuota bool            `json:"over_quota"`
}

type setBaseQuotaRequestDTO struct {
	Capacity int64 `json:"capacity"`
}

type addTemporaryQuotaRequestDTO struct {
	Capacity  int64  `json:"capacity"`
	ExpiresAt string `json:"expires_at"`
}

func (h *QuotaHandler) GetMyQuota(w http.ResponseWriter, r *http.Request) {
	actor := shared.ActorFromContext(r.Context())
	summary, err := h.svc.GetMyQuota(r.Context(), actor)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapQuotaSummaryDTO(summary))
}

func (h *QuotaHandler) AdminListUserQuotas(w http.ResponseWriter, r *http.Request) {
	userID, err := ParseInt64Param(r, "userId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	res, err := h.svc.AdminListUserQuotas(r.Context(), actor, userID)
	if err != nil {
		WriteError(w, err)
		return
	}
	quotas := make([]quotaDTO, 0, len(res.Quotas))
	for _, q := range res.Quotas {
		quotas = append(quotas, mapQuotaDTO(q))
	}
	WriteJSON(w, http.StatusOK, adminUserQuotasResponseDTO{
		Summary: mapQuotaSummaryDTO(res.Summary),
		Quotas:  quotas,
	})
}

func (h *QuotaHandler) AdminSetBaseQuota(w http.ResponseWriter, r *http.Request) {
	userID, err := ParseInt64Param(r, "userId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req setBaseQuotaRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	res, err := h.svc.AdminSetBaseQuota(r.Context(), actor, userID, req.Capacity)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, adminQuotaUpdateResponseDTO{
		Quota:     mapQuotaDTO(res.Quota),
		Summary:   mapQuotaSummaryDTO(res.Summary),
		OverQuota: res.OverQuota,
	})
}

func (h *QuotaHandler) AdminAddTemporaryQuota(w http.ResponseWriter, r *http.Request) {
	userID, err := ParseInt64Param(r, "userId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req addTemporaryQuotaRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	expiresAt, err := time.Parse(time.RFC3339, req.ExpiresAt)
	if err != nil {
		WriteError(w, &shared.ValidationError{Field: "expires_at", Message: "must be RFC3339 timestamp"})
		return
	}
	actor := shared.ActorFromContext(r.Context())
	quota, err := h.svc.AdminAddTemporaryQuota(r.Context(), actor, userID, req.Capacity, expiresAt)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, mapQuotaDTO(quota))
}

func (h *QuotaHandler) AdminDeleteQuota(w http.ResponseWriter, r *http.Request) {
	quotaID, err := ParseInt64Param(r, "quotaId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	if err := h.svc.AdminDeleteQuota(r.Context(), actor, quotaID); err != nil {
		WriteError(w, err)
		return
	}
	WriteNoContent(w)
}

func mapQuotaDTO(q identity.Quota) quotaDTO {
	var exp *string
	if q.ExpiresAt != nil {
		s := q.ExpiresAt.UTC().Format(time.RFC3339)
		exp = &s
	}
	return quotaDTO{
		ID:        q.ID,
		UserID:    q.UserID,
		Capacity:  q.Capacity,
		ExpiresAt: exp,
	}
}

func mapQuotaSummaryDTO(s application.QuotaSummary) quotaSummaryDTO {
	return quotaSummaryDTO{
		TotalCapacity:  s.TotalCapacity,
		UsedBytes:      s.UsedBytes,
		ReservedBytes:  s.ReservedBytes,
		AvailableBytes: s.AvailableBytes,
	}
}
