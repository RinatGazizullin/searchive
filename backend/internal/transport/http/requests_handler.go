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

type AccessRequestService interface {
	CreateAccessRequest(ctx context.Context, actor shared.Actor, input appcollab.CreateAccessRequestInput) (domaincollab.AccessRequest, error)
	ApproveAccessRequest(ctx context.Context, actor shared.Actor, requestID int64, grantedRole shared.Role) (domaincollab.AccessRequest, error)
	DeclineAccessRequest(ctx context.Context, actor shared.Actor, requestID int64) (domaincollab.AccessRequest, error)
	ListProjectAccessRequests(ctx context.Context, actor shared.Actor, projectID int64, status *domaincollab.RequestStatus, page shared.Page) ([]domaincollab.AccessRequest, error)
	ListMyAccessRequests(ctx context.Context, actor shared.Actor, page shared.Page) ([]domaincollab.AccessRequest, error)
}

type RequestsHandler struct {
	service AccessRequestService
}

func NewRequestsHandler(service AccessRequestService) *RequestsHandler {
	return &RequestsHandler{service: service}
}

type createAccessRequestPayload struct {
	NodeID  *int64  `json:"node_id"`
	Message *string `json:"message"`
}

type approveAccessRequestPayload struct {
	GrantedRole shared.Role `json:"granted_role"`
}

type accessRequestDTO struct {
	ID                int64                      `json:"id"`
	ProjectID         int64                      `json:"project_id"`
	ProjectName       string                     `json:"project_name,omitempty"`
	NodeID            *int64                     `json:"node_id"`
	NodeName          *string                    `json:"node_name"`
	NodeType          *string                    `json:"node_type,omitempty"`
	RequesterID       int64                      `json:"requester_id"`
	RequesterUsername string                     `json:"requester_username,omitempty"`
	Message           *string                    `json:"message"`
	Status            domaincollab.RequestStatus `json:"status"`
	GrantedRole       *shared.Role               `json:"granted_role"`
	ReviewedBy        *int64                     `json:"reviewed_by"`
	CreatedAt         time.Time                  `json:"created_at"`
	ReviewedAt        *time.Time                 `json:"reviewed_at"`
}

func (h *RequestsHandler) ListMyAccessRequests(w http.ResponseWriter, r *http.Request) {
	page := ParsePage(r, 50, 200)
	items, err := h.service.ListMyAccessRequests(r.Context(), shared.ActorFromContext(r.Context()), page)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapAccessRequestsToDTO(items))
}

func (h *RequestsHandler) ListProjectAccessRequests(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	status, err := parseAccessRequestStatusQuery(r)
	if err != nil {
		WriteError(w, err)
		return
	}
	page := ParsePage(r, 50, 200)
	items, err := h.service.ListProjectAccessRequests(r.Context(), shared.ActorFromContext(r.Context()), projectID, status, page)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapAccessRequestsToDTO(items))
}

func (h *RequestsHandler) CreateAccessRequest(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var payload createAccessRequestPayload
	if err := DecodeJSON(r, &payload); err != nil {
		WriteError(w, err)
		return
	}
	created, err := h.service.CreateAccessRequest(r.Context(), shared.ActorFromContext(r.Context()), appcollab.CreateAccessRequestInput{
		ProjectID: projectID,
		NodeID:    payload.NodeID,
		Message:   payload.Message,
	})
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, mapAccessRequestToDTO(created))
}

func (h *RequestsHandler) ApproveAccessRequest(w http.ResponseWriter, r *http.Request) {
	requestID, err := ParseInt64Param(r, "requestId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var payload approveAccessRequestPayload
	if err := DecodeJSON(r, &payload); err != nil {
		WriteError(w, err)
		return
	}
	approved, err := h.service.ApproveAccessRequest(r.Context(), shared.ActorFromContext(r.Context()), requestID, payload.GrantedRole)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapAccessRequestToDTO(approved))
}

func (h *RequestsHandler) DeclineAccessRequest(w http.ResponseWriter, r *http.Request) {
	requestID, err := ParseInt64Param(r, "requestId")
	if err != nil {
		WriteError(w, err)
		return
	}
	declined, err := h.service.DeclineAccessRequest(r.Context(), shared.ActorFromContext(r.Context()), requestID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapAccessRequestToDTO(declined))
}

func parseAccessRequestStatusQuery(r *http.Request) (*domaincollab.RequestStatus, error) {
	raw := strings.TrimSpace(r.URL.Query().Get("status"))
	if raw == "" {
		return nil, nil
	}
	status := domaincollab.RequestStatus(raw)
	if !status.Valid() {
		return nil, &shared.ValidationError{Field: "status", Message: "invalid request status"}
	}
	return &status, nil
}

func mapAccessRequestToDTO(req domaincollab.AccessRequest) accessRequestDTO {
	return accessRequestDTO{
		ID:                req.ID,
		ProjectID:         req.ProjectID,
		ProjectName:       req.ProjectName,
		NodeID:            req.NodeID,
		NodeName:          req.NodeName,
		NodeType:          req.NodeType,
		RequesterID:       req.RequesterID,
		RequesterUsername: req.RequesterUsername,
		Message:           req.Message,
		Status:            req.Status,
		GrantedRole:       req.GrantedRole,
		ReviewedBy:        req.ReviewedBy,
		CreatedAt:         req.CreatedAt,
		ReviewedAt:        req.ReviewedAt,
	}
}

func mapAccessRequestsToDTO(items []domaincollab.AccessRequest) []accessRequestDTO {
	out := make([]accessRequestDTO, 0, len(items))
	for _, req := range items {
		out = append(out, mapAccessRequestToDTO(req))
	}
	return out
}
