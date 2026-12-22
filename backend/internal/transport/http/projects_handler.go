package http

import (
	"context"
	"net/http"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	appworkspace "github.com/RinatGazizullin/searchive/backend/internal/application/workspace"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/workspace"
)

type ProjectService interface {
	ListProjects(ctx context.Context, actor shared.Actor, scope appworkspace.ProjectScope, page shared.Page) ([]workspace.ProjectListItem, error)
	CreateProject(ctx context.Context, actor shared.Actor, cmd appworkspace.CreateProjectCommand) (workspace.Project, error)
	GetProject(ctx context.Context, actor shared.Actor, projectID int64) (workspace.ProjectDetails, error)
	UpdateProject(ctx context.Context, actor shared.Actor, projectID int64, cmd appworkspace.UpdateProjectCommand) (workspace.Project, error)
	DeleteProject(ctx context.Context, actor shared.Actor, projectID int64) error
	ListProjectMembers(ctx context.Context, actor shared.Actor, projectID int64) ([]workspace.ProjectMember, error)
	UpdateProjectMemberRole(ctx context.Context, actor shared.Actor, projectID, targetUserID int64, newRole shared.Role) (workspace.ProjectMember, error)
	RemoveProjectMember(ctx context.Context, actor shared.Actor, projectID, targetUserID int64) error
	ListNodeRoles(ctx context.Context, actor shared.Actor, nodeID int64) ([]workspace.NodeRole, error)
	ListMySharedNodes(ctx context.Context, actor shared.Actor) ([]workspace.SharedNode, error)
	UpsertNodeRole(ctx context.Context, actor shared.Actor, nodeID, targetUserID int64, role shared.Role) (workspace.NodeRole, error)
	DeleteNodeRole(ctx context.Context, actor shared.Actor, nodeID, targetUserID int64) error
}

type OwnershipTransferService interface {
	ListIncoming(ctx context.Context, actor shared.Actor, status *workspace.TransferStatus) ([]workspace.OwnershipTransfer, error)
	Create(ctx context.Context, actor shared.Actor, projectID, toUserID int64) (workspace.OwnershipTransfer, error)
	Accept(ctx context.Context, actor shared.Actor, transferID int64) (workspace.OwnershipTransfer, error)
	Decline(ctx context.Context, actor shared.Actor, transferID int64) (workspace.OwnershipTransfer, error)
	Revoke(ctx context.Context, actor shared.Actor, transferID int64) (workspace.OwnershipTransfer, error)
}

type ProjectsHandler struct {
	projects  ProjectService
	transfers OwnershipTransferService
}

func NewProjectsHandler(projects ProjectService, transfers OwnershipTransferService) *ProjectsHandler {
	return &ProjectsHandler{
		projects:  projects,
		transfers: transfers,
	}
}

func (h *ProjectsHandler) RegisterRoutes(
	r chi.Router,
	optionalAuth func(http.Handler) http.Handler,
	requireAuth func(http.Handler) http.Handler,
) {
	r.Group(func(or chi.Router) {
		or.Use(optionalAuth)
		or.Get("/api/projects", h.ListProjects)
		or.Get("/api/projects/{projectId}", h.GetProject)
	})

	r.Group(func(pr chi.Router) {
		pr.Use(requireAuth)
		pr.Post("/api/projects", h.CreateProject)
		pr.Patch("/api/projects/{projectId}", h.UpdateProject)
		pr.Delete("/api/projects/{projectId}", h.DeleteProject)

		pr.Get("/api/projects/{projectId}/members", h.ListProjectMembers)
		pr.Patch("/api/projects/{projectId}/members/{userId}", h.UpdateProjectMemberRole)
		pr.Delete("/api/projects/{projectId}/members/{userId}", h.RemoveProjectMember)

		pr.Get("/api/shared-nodes", h.ListMySharedNodes)
		pr.Get("/api/nodes/{nodeId}/roles", h.ListNodeRoles)
		pr.Put("/api/nodes/{nodeId}/roles/{userId}", h.UpsertNodeRole)
		pr.Delete("/api/nodes/{nodeId}/roles/{userId}", h.DeleteNodeRole)

		pr.Get("/api/ownership-transfers", h.ListIncomingOwnershipTransfers)
		pr.Post("/api/projects/{projectId}/ownership-transfers", h.CreateOwnershipTransfer)
		pr.Post("/api/ownership-transfers/{transferId}/accept", h.AcceptOwnershipTransfer)
		pr.Post("/api/ownership-transfers/{transferId}/decline", h.DeclineOwnershipTransfer)
		pr.Post("/api/ownership-transfers/{transferId}/revoke", h.RevokeOwnershipTransfer)
	})
}

type createProjectRequestDTO struct {
	Name        string  `json:"name"`
	Description *string `json:"description"`
	ProjectType *string `json:"project_type"`
}

type updateProjectRequestDTO struct {
	Name              *string `json:"name"`
	UpdateDescription bool    `json:"update_description"`
	Description       *string `json:"description"`
	ProjectType       *string `json:"project_type"`
}

type projectDTO struct {
	ID          int64   `json:"id"`
	Name        string  `json:"name"`
	Description *string `json:"description"`
	OwnerID     int64   `json:"owner_id"`
	CreatedAt   string  `json:"created_at"`
	ProjectType string  `json:"project_type"`
}

type projectListItemDTO struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Description   *string `json:"description"`
	OwnerID       int64   `json:"owner_id"`
	CreatedAt     string  `json:"created_at"`
	ProjectType   string  `json:"project_type"`
	OwnerUsername *string `json:"owner_username,omitempty"`
	RoleType      *string `json:"role_type,omitempty"`
	JoinedAt      *string `json:"joined_at,omitempty"`
}

type projectDetailsDTO struct {
	ID            int64   `json:"id"`
	Name          string  `json:"name"`
	Description   *string `json:"description"`
	OwnerID       int64   `json:"owner_id"`
	CreatedAt     string  `json:"created_at"`
	ProjectType   string  `json:"project_type"`
	EffectiveRole string  `json:"effective_role"`
}

type projectMemberDTO struct {
	ProjectID  int64   `json:"project_id"`
	UserID     int64   `json:"user_id"`
	Username   string  `json:"username"`
	FirstName  *string `json:"first_name"`
	SecondName *string `json:"second_name"`
	RoleType   string  `json:"role_type"`
	JoinedAt   string  `json:"joined_at"`
}

type roleUpdateRequestDTO struct {
	RoleType string `json:"role_type"`
}

type nodeRoleDTO struct {
	NodeID     int64   `json:"node_id"`
	UserID     int64   `json:"user_id"`
	Username   string  `json:"username,omitempty"`
	FirstName  *string `json:"first_name"`
	SecondName *string `json:"second_name"`
	RoleType   string  `json:"role_type"`
	JoinedAt   string  `json:"joined_at"`
}

type sharedNodeDTO struct {
	NodeID        int64   `json:"node_id"`
	ProjectID     int64   `json:"project_id"`
	ProjectName   string  `json:"project_name"`
	OwnerUsername string  `json:"owner_username"`
	NodeName      string  `json:"node_name"`
	NodeType      string  `json:"node_type"`
	FileKind      *string `json:"file_kind"`
	RoleType      string  `json:"role_type"`
	JoinedAt      string  `json:"joined_at"`
}

type createTransferRequestDTO struct {
	ToUserID int64 `json:"to_user_id"`
}

type ownershipTransferDTO struct {
	ID           int64   `json:"id"`
	ProjectID    int64   `json:"project_id"`
	ProjectName  *string `json:"project_name,omitempty"`
	FromUserID   int64   `json:"from_user_id"`
	FromUsername *string `json:"from_username,omitempty"`
	ToUserID     int64   `json:"to_user_id"`
	Status       string  `json:"status"`
	CreatedAt    string  `json:"created_at"`
	ExpiresAt    string  `json:"expires_at"`
	ResolvedAt   *string `json:"resolved_at"`
}

func (h *ProjectsHandler) ListProjects(w http.ResponseWriter, r *http.Request) {
	actor := shared.ActorFromContext(r.Context())
	scope := appworkspace.ProjectScope(strings.TrimSpace(r.URL.Query().Get("scope")))
	page := ParsePage(r, 50, 200)

	items, err := h.projects.ListProjects(r.Context(), actor, scope, page)
	if err != nil {
		WriteError(w, err)
		return
	}

	out := make([]projectListItemDTO, 0, len(items))
	for _, item := range items {
		dto := projectListItemDTO{
			ID:            item.ID,
			Name:          item.Name,
			Description:   item.Description,
			OwnerID:       item.OwnerID,
			CreatedAt:     item.CreatedAt.UTC().Format(time.RFC3339),
			ProjectType:   string(item.ProjectType),
			OwnerUsername: item.OwnerUsername,
		}
		if item.RoleType != nil {
			role := string(*item.RoleType)
			dto.RoleType = &role
		}
		if item.JoinedAt != nil {
			joined := item.JoinedAt.UTC().Format(time.RFC3339)
			dto.JoinedAt = &joined
		}
		out = append(out, dto)
	}
	WriteJSON(w, http.StatusOK, out)
}

func (h *ProjectsHandler) CreateProject(w http.ResponseWriter, r *http.Request) {
	var req createProjectRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	var ptype *workspace.ProjectType
	if req.ProjectType != nil {
		t := workspace.ProjectType(*req.ProjectType)
		ptype = &t
	}
	actor := shared.ActorFromContext(r.Context())
	project, err := h.projects.CreateProject(r.Context(), actor, appworkspace.CreateProjectCommand{
		Name:        req.Name,
		Description: req.Description,
		ProjectType: ptype,
	})
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, mapProjectDTO(project))
}

func (h *ProjectsHandler) GetProject(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	details, err := h.projects.GetProject(r.Context(), actor, projectID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, projectDetailsDTO{
		ID:            details.ID,
		Name:          details.Name,
		Description:   details.Description,
		OwnerID:       details.OwnerID,
		CreatedAt:     details.CreatedAt.UTC().Format(time.RFC3339),
		ProjectType:   string(details.ProjectType),
		EffectiveRole: string(details.EffectiveRole),
	})
}

func (h *ProjectsHandler) UpdateProject(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req updateProjectRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	var ptype *workspace.ProjectType
	if req.ProjectType != nil {
		t := workspace.ProjectType(*req.ProjectType)
		ptype = &t
	}
	actor := shared.ActorFromContext(r.Context())
	project, err := h.projects.UpdateProject(r.Context(), actor, projectID, appworkspace.UpdateProjectCommand{
		Name:              req.Name,
		UpdateDescription: req.UpdateDescription,
		Description:       req.Description,
		ProjectType:       ptype,
	})
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapProjectDTO(project))
}

func (h *ProjectsHandler) DeleteProject(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	if err := h.projects.DeleteProject(r.Context(), actor, projectID); err != nil {
		WriteError(w, err)
		return
	}
	WriteNoContent(w)
}

func (h *ProjectsHandler) ListProjectMembers(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	members, err := h.projects.ListProjectMembers(r.Context(), actor, projectID)
	if err != nil {
		WriteError(w, err)
		return
	}
	out := make([]projectMemberDTO, 0, len(members))
	for _, m := range members {
		out = append(out, mapProjectMemberDTO(m))
	}
	WriteJSON(w, http.StatusOK, out)
}

func (h *ProjectsHandler) UpdateProjectMemberRole(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	userID, err := ParseInt64Param(r, "userId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req roleUpdateRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	member, err := h.projects.UpdateProjectMemberRole(r.Context(), actor, projectID, userID, shared.Role(req.RoleType))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapProjectMemberDTO(member))
}

func (h *ProjectsHandler) RemoveProjectMember(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	userID, err := ParseInt64Param(r, "userId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	if err := h.projects.RemoveProjectMember(r.Context(), actor, projectID, userID); err != nil {
		WriteError(w, err)
		return
	}
	WriteNoContent(w)
}

func (h *ProjectsHandler) ListMySharedNodes(w http.ResponseWriter, r *http.Request) {
	actor := shared.ActorFromContext(r.Context())
	items, err := h.projects.ListMySharedNodes(r.Context(), actor)
	if err != nil {
		WriteError(w, err)
		return
	}
	out := make([]sharedNodeDTO, 0, len(items))
	for _, item := range items {
		out = append(out, sharedNodeDTO{
			NodeID:        item.NodeID,
			ProjectID:     item.ProjectID,
			ProjectName:   item.ProjectName,
			OwnerUsername: item.OwnerUsername,
			NodeName:      item.NodeName,
			NodeType:      item.NodeType,
			FileKind:      item.FileKind,
			RoleType:      string(item.RoleType),
			JoinedAt:      item.JoinedAt.UTC().Format(time.RFC3339),
		})
	}
	WriteJSON(w, http.StatusOK, out)
}

func (h *ProjectsHandler) ListNodeRoles(w http.ResponseWriter, r *http.Request) {
	nodeID, err := ParseInt64Param(r, "nodeId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	roles, err := h.projects.ListNodeRoles(r.Context(), actor, nodeID)
	if err != nil {
		WriteError(w, err)
		return
	}
	out := make([]nodeRoleDTO, 0, len(roles))
	for _, nr := range roles {
		out = append(out, mapNodeRoleDTO(nr))
	}
	WriteJSON(w, http.StatusOK, out)
}

func (h *ProjectsHandler) UpsertNodeRole(w http.ResponseWriter, r *http.Request) {
	nodeID, err := ParseInt64Param(r, "nodeId")
	if err != nil {
		WriteError(w, err)
		return
	}
	userID, err := ParseInt64Param(r, "userId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req roleUpdateRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	nr, err := h.projects.UpsertNodeRole(r.Context(), actor, nodeID, userID, shared.Role(req.RoleType))
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapNodeRoleDTO(nr))
}

func (h *ProjectsHandler) DeleteNodeRole(w http.ResponseWriter, r *http.Request) {
	nodeID, err := ParseInt64Param(r, "nodeId")
	if err != nil {
		WriteError(w, err)
		return
	}
	userID, err := ParseInt64Param(r, "userId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	if err := h.projects.DeleteNodeRole(r.Context(), actor, nodeID, userID); err != nil {
		WriteError(w, err)
		return
	}
	WriteNoContent(w)
}

func (h *ProjectsHandler) ListIncomingOwnershipTransfers(w http.ResponseWriter, r *http.Request) {
	var status *workspace.TransferStatus
	if raw := strings.TrimSpace(r.URL.Query().Get("status")); raw != "" {
		st := workspace.TransferStatus(raw)
		status = &st
	}
	actor := shared.ActorFromContext(r.Context())
	transfers, err := h.transfers.ListIncoming(r.Context(), actor, status)
	if err != nil {
		WriteError(w, err)
		return
	}
	out := make([]ownershipTransferDTO, 0, len(transfers))
	for _, tr := range transfers {
		out = append(out, mapOwnershipTransferDTO(tr))
	}
	WriteJSON(w, http.StatusOK, out)
}

func (h *ProjectsHandler) CreateOwnershipTransfer(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req createTransferRequestDTO
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	tr, err := h.transfers.Create(r.Context(), actor, projectID, req.ToUserID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, mapOwnershipTransferDTO(tr))
}

func (h *ProjectsHandler) AcceptOwnershipTransfer(w http.ResponseWriter, r *http.Request) {
	transferID, err := ParseInt64Param(r, "transferId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	tr, err := h.transfers.Accept(r.Context(), actor, transferID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapOwnershipTransferDTO(tr))
}

func (h *ProjectsHandler) DeclineOwnershipTransfer(w http.ResponseWriter, r *http.Request) {
	transferID, err := ParseInt64Param(r, "transferId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	tr, err := h.transfers.Decline(r.Context(), actor, transferID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapOwnershipTransferDTO(tr))
}

func (h *ProjectsHandler) RevokeOwnershipTransfer(w http.ResponseWriter, r *http.Request) {
	transferID, err := ParseInt64Param(r, "transferId")
	if err != nil {
		WriteError(w, err)
		return
	}
	actor := shared.ActorFromContext(r.Context())
	tr, err := h.transfers.Revoke(r.Context(), actor, transferID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapOwnershipTransferDTO(tr))
}

func mapProjectDTO(p workspace.Project) projectDTO {
	return projectDTO{
		ID:          p.ID,
		Name:        p.Name,
		Description: p.Description,
		OwnerID:     p.OwnerID,
		CreatedAt:   p.CreatedAt.UTC().Format(time.RFC3339),
		ProjectType: string(p.ProjectType),
	}
}

func mapProjectMemberDTO(m workspace.ProjectMember) projectMemberDTO {
	return projectMemberDTO{
		ProjectID:  m.ProjectID,
		UserID:     m.UserID,
		Username:   m.Username,
		FirstName:  m.FirstName,
		SecondName: m.SecondName,
		RoleType:   string(m.RoleType),
		JoinedAt:   m.JoinedAt.UTC().Format(time.RFC3339),
	}
}

func mapNodeRoleDTO(nr workspace.NodeRole) nodeRoleDTO {
	return nodeRoleDTO{
		NodeID:     nr.NodeID,
		UserID:     nr.UserID,
		Username:   nr.Username,
		FirstName:  nr.FirstName,
		SecondName: nr.SecondName,
		RoleType:   string(nr.RoleType),
		JoinedAt:   nr.JoinedAt.UTC().Format(time.RFC3339),
	}
}

func mapOwnershipTransferDTO(tr workspace.OwnershipTransfer) ownershipTransferDTO {
	var resolved *string
	if tr.ResolvedAt != nil {
		s := tr.ResolvedAt.UTC().Format(time.RFC3339)
		resolved = &s
	}
	return ownershipTransferDTO{
		ID:           tr.ID,
		ProjectID:    tr.ProjectID,
		ProjectName:  tr.ProjectName,
		FromUserID:   tr.FromUserID,
		FromUsername: tr.FromUsername,
		ToUserID:     tr.ToUserID,
		Status:       string(tr.Status),
		CreatedAt:    tr.CreatedAt.UTC().Format(time.RFC3339),
		ExpiresAt:    tr.ExpiresAt.UTC().Format(time.RFC3339),
		ResolvedAt:   resolved,
	}
}
