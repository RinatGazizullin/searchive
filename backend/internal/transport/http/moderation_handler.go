package http

import (
	"context"
	"net/http"
	"strings"
	"time"

	appmod "github.com/RinatGazizullin/searchive/backend/internal/application/moderation"
	domainmod "github.com/RinatGazizullin/searchive/backend/internal/domain/moderation"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type ModerationService interface {
	CreateReport(ctx context.Context, actor shared.Actor, input appmod.CreateReportInput) (domainmod.Report, error)
	ListQueue(ctx context.Context, actor shared.Actor, status domainmod.Status, reason *domainmod.Reason, page shared.Page) ([]domainmod.Report, error)
	ClaimReport(ctx context.Context, actor shared.Actor, reportID int64) (domainmod.Report, error)
	ResolveReport(ctx context.Context, actor shared.Actor, reportID int64, input appmod.ResolveReportInput) (domainmod.Report, error)
}

type ModerationHandler struct {
	service ModerationService
}

func NewModerationHandler(service ModerationService) *ModerationHandler {
	return &ModerationHandler{service: service}
}

type createAbuseReportPayload struct {
	ProjectID  *int64           `json:"project_id"`
	FileID     *int64           `json:"file_id"`
	SnapshotID *int64           `json:"snapshot_id"`
	Reason     domainmod.Reason `json:"reason"`
}

type resolveAbuseReportPayload struct {
	Decision          domainmod.Decision `json:"decision"`
	ResolutionActions []domainmod.Action `json:"resolution_actions"`
	Resolution        *string            `json:"resolution"`
}

type abuseReportDTO struct {
	ID                int64               `json:"id"`
	ProjectID         *int64              `json:"project_id"`
	ProjectName       *string             `json:"project_name"`
	FileID            *int64              `json:"file_id"`
	FileName          *string             `json:"file_name"`
	SnapshotID        *int64              `json:"snapshot_id"`
	ReporterID        *int64              `json:"reporter_id"`
	ReporterUsername  *string             `json:"reporter_username"`
	Reason            domainmod.Reason    `json:"reason"`
	Status            domainmod.Status    `json:"status"`
	ModeratorID       *int64              `json:"moderator_id"`
	ModeratorUsername *string             `json:"moderator_username"`
	Decision          *domainmod.Decision `json:"decision"`
	ResolutionActions []domainmod.Action  `json:"resolution_actions"`
	Resolution        *string             `json:"resolution"`
	CreatedAt         time.Time           `json:"created_at"`
	ResolvedAt        *time.Time          `json:"resolved_at"`
}

func (h *ModerationHandler) CreateAbuseReport(w http.ResponseWriter, r *http.Request) {
	var payload createAbuseReportPayload
	if err := DecodeJSON(r, &payload); err != nil {
		WriteError(w, err)
		return
	}
	created, err := h.service.CreateReport(r.Context(), shared.ActorFromContext(r.Context()), appmod.CreateReportInput{
		ProjectID:  payload.ProjectID,
		FileID:     payload.FileID,
		SnapshotID: payload.SnapshotID,
		Reason:     payload.Reason,
	})
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, mapAbuseReportToDTO(created))
}

func (h *ModerationHandler) ListAbuseReportQueue(w http.ResponseWriter, r *http.Request) {
	status := domainmod.StatusPending
	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		status = domainmod.Status(raw)
		if !status.Valid() {
			WriteError(w, &shared.ValidationError{Field: "status", Message: "invalid report status"})
			return
		}
	}

	var reason *domainmod.Reason
	if raw := strings.TrimSpace(r.URL.Query().Get("reason")); raw != "" {
		parsed := domainmod.Reason(raw)
		if !parsed.Valid() {
			WriteError(w, &shared.ValidationError{Field: "reason", Message: "invalid abuse reason"})
			return
		}
		reason = &parsed
	}

	page := ParsePage(r, 50, 200)
	items, err := h.service.ListQueue(r.Context(), shared.ActorFromContext(r.Context()), status, reason, page)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapAbuseReportsToDTO(items))
}

func (h *ModerationHandler) ClaimAbuseReport(w http.ResponseWriter, r *http.Request) {
	reportID, err := ParseInt64Param(r, "reportId")
	if err != nil {
		WriteError(w, err)
		return
	}
	claimed, err := h.service.ClaimReport(r.Context(), shared.ActorFromContext(r.Context()), reportID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapAbuseReportToDTO(claimed))
}

func (h *ModerationHandler) ResolveAbuseReport(w http.ResponseWriter, r *http.Request) {
	reportID, err := ParseInt64Param(r, "reportId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var payload resolveAbuseReportPayload
	if err := DecodeJSON(r, &payload); err != nil {
		WriteError(w, err)
		return
	}
	resolved, err := h.service.ResolveReport(r.Context(), shared.ActorFromContext(r.Context()), reportID, appmod.ResolveReportInput{
		Decision:          payload.Decision,
		ResolutionActions: payload.ResolutionActions,
		Resolution:        payload.Resolution,
	})
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapAbuseReportToDTO(resolved))
}

func mapAbuseReportToDTO(report domainmod.Report) abuseReportDTO {
	actions := report.ResolutionActions
	if actions == nil {
		actions = []domainmod.Action{}
	}
	return abuseReportDTO{
		ID:                report.ID,
		ProjectID:         report.ProjectID,
		ProjectName:       report.ProjectName,
		FileID:            report.FileID,
		FileName:          report.FileName,
		SnapshotID:        report.SnapshotID,
		ReporterID:        report.ReporterID,
		ReporterUsername:  report.ReporterUsername,
		Reason:            report.Reason,
		Status:            report.Status,
		ModeratorID:       report.ModeratorID,
		ModeratorUsername: report.ModeratorUsername,
		Decision:          report.Decision,
		ResolutionActions: actions,
		Resolution:        report.Resolution,
		CreatedAt:         report.CreatedAt,
		ResolvedAt:        report.ResolvedAt,
	}
}

func mapAbuseReportsToDTO(items []domainmod.Report) []abuseReportDTO {
	out := make([]abuseReportDTO, 0, len(items))
	for _, report := range items {
		out = append(out, mapAbuseReportToDTO(report))
	}
	return out
}
