package http

import (
	"context"
	"net/http"
	"strings"
	"time"

	appcollab "github.com/RinatGazizullin/searchive/backend/internal/application/collaboration"
	domaincollab "github.com/RinatGazizullin/searchive/backend/internal/domain/collaboration"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type InvitationService interface {
	SendInvitation(ctx context.Context, actor shared.Actor, input appcollab.SendInvitationInput) (domaincollab.Invitation, error)
	AcceptInvitation(ctx context.Context, actor shared.Actor, invitationID int64) (domaincollab.Invitation, error)
	DeclineInvitation(ctx context.Context, actor shared.Actor, invitationID int64) (domaincollab.Invitation, error)
	RevokeInvitation(ctx context.Context, actor shared.Actor, invitationID int64) (domaincollab.Invitation, error)
	ListIncomingInvitations(ctx context.Context, actor shared.Actor, status *domaincollab.InvitationStatus, page shared.Page) ([]domaincollab.Invitation, error)
	ListProjectInvitations(ctx context.Context, actor shared.Actor, projectID int64, status *domaincollab.InvitationStatus, page shared.Page) ([]domaincollab.Invitation, error)
}

type InvitationsHandler struct {
	service InvitationService
}

func NewInvitationsHandler(service InvitationService) *InvitationsHandler {
	return &InvitationsHandler{service: service}
}

type createInvitationPayload struct {
	NodeID    *int64      `json:"node_id"`
	InviteeID int64       `json:"invitee_id"`
	Role      shared.Role `json:"role"`
}

type invitationDTO struct {
	ID              int64                         `json:"id"`
	ProjectID       int64                         `json:"project_id"`
	ProjectName     string                        `json:"project_name,omitempty"`
	NodeID          *int64                        `json:"node_id"`
	NodeName        *string                       `json:"node_name"`
	NodeType        *string                       `json:"node_type,omitempty"`
	InviterID       *int64                        `json:"inviter_id"`
	InviterUsername *string                       `json:"inviter_username"`
	InviteeID       int64                         `json:"invitee_id"`
	InviteeUsername string                        `json:"invitee_username,omitempty"`
	Role            shared.Role                   `json:"role"`
	Status          domaincollab.InvitationStatus `json:"status"`
	CreatedAt       time.Time                     `json:"created_at"`
	ExpiresAt       time.Time                     `json:"expires_at"`
}

func (h *InvitationsHandler) ListIncomingInvitations(w http.ResponseWriter, r *http.Request) {
	status, err := parseInvitationStatusQuery(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	page := ParsePage(r, 50, 200)
	items, err := h.service.ListIncomingInvitations(r.Context(), shared.ActorFromContext(r.Context()), status, page)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapInvitationsToDTO(items))
}

func (h *InvitationsHandler) ListProjectInvitations(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	status, err := parseInvitationStatusQuery(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	page := ParsePage(r, 50, 200)
	items, err := h.service.ListProjectInvitations(r.Context(), shared.ActorFromContext(r.Context()), projectID, status, page)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapInvitationsToDTO(items))
}

func (h *InvitationsHandler) CreateInvitation(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var payload createInvitationPayload
	if err := DecodeJSON(r, &payload); err != nil {
		WriteError(w, err)
		return
	}
	created, err := h.service.SendInvitation(r.Context(), shared.ActorFromContext(r.Context()), appcollab.SendInvitationInput{
		ProjectID: projectID,
		NodeID:    payload.NodeID,
		InviteeID: payload.InviteeID,
		Role:      payload.Role,
	})
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, mapInvitationToDTO(created))
}

func (h *InvitationsHandler) AcceptInvitation(w http.ResponseWriter, r *http.Request) {
	invitationID, err := ParseInt64Param(r, "invitationId")
	if err != nil {
		WriteError(w, err)
		return
	}
	updated, err := h.service.AcceptInvitation(r.Context(), shared.ActorFromContext(r.Context()), invitationID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapInvitationToDTO(updated))
}

func (h *InvitationsHandler) DeclineInvitation(w http.ResponseWriter, r *http.Request) {
	invitationID, err := ParseInt64Param(r, "invitationId")
	if err != nil {
		WriteError(w, err)
		return
	}
	updated, err := h.service.DeclineInvitation(r.Context(), shared.ActorFromContext(r.Context()), invitationID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapInvitationToDTO(updated))
}

func (h *InvitationsHandler) RevokeInvitation(w http.ResponseWriter, r *http.Request) {
	invitationID, err := ParseInt64Param(r, "invitationId")
	if err != nil {
		WriteError(w, err)
		return
	}
	updated, err := h.service.RevokeInvitation(r.Context(), shared.ActorFromContext(r.Context()), invitationID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapInvitationToDTO(updated))
}

func parseInvitationStatusQuery(r *http.Request) (*domaincollab.InvitationStatus, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("status"))
	if raw == "" {
		return nil, nil
	}
	status := domaincollab.InvitationStatus(raw)
	if !status.Valid() {
		return nil, &shared.ValidationError{Field: "status", Message: "invalid invitation status"}
	}
	return &status, nil
}

func mapInvitationToDTO(inv domaincollab.Invitation) invitationDTO {
	return invitationDTO{
		ID:              inv.ID,
		ProjectID:       inv.ProjectID,
		ProjectName:     inv.ProjectName,
		NodeID:          inv.NodeID,
		NodeName:        inv.NodeName,
		NodeType:        inv.NodeType,
		InviterID:       inv.InviterID,
		InviterUsername: inv.InviterUsername,
		InviteeID:       inv.InviteeID,
		InviteeUsername: inv.InviteeUsername,
		Role:            inv.Role,
		Status:          inv.Status,
		CreatedAt:       inv.CreatedAt,
		ExpiresAt:       inv.ExpiresAt,
	}
}

func mapInvitationsToDTO(items []domaincollab.Invitation) []invitationDTO {
	out := make([]invitationDTO, 0, len(items))
	for _, inv := range items {
		out = append(out, mapInvitationToDTO(inv))
	}
	return out
}
