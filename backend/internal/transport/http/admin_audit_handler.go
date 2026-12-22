package http

import (
	"context"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"
	"time"

	domainactivity "github.com/RinatGazizullin/searchive/backend/internal/domain/activity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type AdminAuditService interface {
	ListGlobalActivity(ctx context.Context, actor shared.Actor, filter domainactivity.GlobalFilter) ([]domainactivity.Event, error)
	ListAdminLoginAudit(ctx context.Context, actor shared.Actor, page shared.Page) ([]domainactivity.AdminLoginAudit, error)
}

type AdminAuditHandler struct {
	service AdminAuditService
}

func NewAdminAuditHandler(service AdminAuditService) *AdminAuditHandler {
	return &AdminAuditHandler{service: service}
}

type adminLoginAuditDTO struct {
	ID            int64           `json:"id"`
	UserID        *int64          `json:"user_id"`
	ActorUsername *string         `json:"actor_username"`
	Details       json.RawMessage `json:"details"`
	CreatedAt     time.Time       `json:"created_at"`
}

func (h *AdminAuditHandler) ListGlobalActivity(w http.ResponseWriter, r *http.Request) {
	q := r.URL.Query()
	filter := domainactivity.GlobalFilter{
		Page: ParsePage(r, 50, 200),
	}

	if action := strings.TrimSpace(q.Get("action")); action != "" {
		filter.Action = &action
	}
	if raw := strings.TrimSpace(q.Get("user_id")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			WriteError(w, &shared.ValidationError{Field: "user_id", Message: "must be a positive integer"})
			return
		}
		filter.UserID = &v
	}
	if raw := strings.TrimSpace(q.Get("project_id")); raw != "" {
		v, err := strconv.ParseInt(raw, 10, 64)
		if err != nil || v <= 0 {
			WriteError(w, &shared.ValidationError{Field: "project_id", Message: "must be a positive integer"})
			return
		}
		filter.ProjectID = &v
	}
	if raw := strings.TrimSpace(q.Get("from_time")); raw != "" {
		t, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			WriteError(w, &shared.ValidationError{Field: "from_time", Message: "must be an RFC3339 timestamp"})
			return
		}
		filter.FromTime = &t
	}
	if raw := strings.TrimSpace(q.Get("to_time")); raw != "" {
		t, err := time.Parse(time.RFC3339Nano, raw)
		if err != nil {
			WriteError(w, &shared.ValidationError{Field: "to_time", Message: "must be an RFC3339 timestamp"})
			return
		}
		filter.ToTime = &t
	}

	events, err := h.service.ListGlobalActivity(r.Context(), shared.ActorFromContext(r.Context()), filter)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapActivityEventsToDTO(events))
}

func (h *AdminAuditHandler) ListAdminLoginAudit(w http.ResponseWriter, r *http.Request) {
	page := ParsePage(r, 50, 200)
	entries, err := h.service.ListAdminLoginAudit(r.Context(), shared.ActorFromContext(r.Context()), page)
	if err != nil {
		WriteError(w, err)
		return
	}
	out := make([]adminLoginAuditDTO, 0, len(entries))
	for _, entry := range entries {
		var details json.RawMessage
		if len(entry.Details) > 0 {
			details = entry.Details
		}
		out = append(out, adminLoginAuditDTO{
			ID:            entry.ID,
			UserID:        entry.UserID,
			ActorUsername: entry.ActorUsername,
			Details:       details,
			CreatedAt:     entry.CreatedAt,
		})
	}
	WriteJSON(w, http.StatusOK, out)
}
