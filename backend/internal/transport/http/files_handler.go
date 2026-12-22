package http

import (
	"context"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"

	appstorage "github.com/RinatGazizullin/searchive/backend/internal/application/storage"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

type FilesService interface {
	ListFolderChildren(ctx context.Context, actor shared.Actor, projectID int64, parentID *int64) ([]domain.FileNode, error)
	CreateFolder(ctx context.Context, actor shared.Actor, input appstorage.CreateFolderInput) (domain.FileNode, error)
	ListTrash(ctx context.Context, actor shared.Actor, projectID int64, page shared.Page) ([]domain.FileNode, error)
	GetNodeDetails(ctx context.Context, actor shared.Actor, nodeID int64) (domain.NodeDetails, error)
	UpdateNode(ctx context.Context, actor shared.Actor, input appstorage.UpdateNodeInput) (domain.FileNode, error)
	DeleteNodePermanently(ctx context.Context, actor shared.Actor, nodeID int64) error
	TrashNode(ctx context.Context, actor shared.Actor, nodeID int64) (domain.FileNode, error)
	RestoreNode(ctx context.Context, actor shared.Actor, nodeID int64) (domain.FileNode, error)
	AddUserTag(ctx context.Context, actor shared.Actor, nodeID int64, tag string) (domain.UserTag, error)
	RemoveUserTag(ctx context.Context, actor shared.Actor, nodeID int64, tag string) error
}

type FilesHandler struct {
	svc FilesService
}

func NewFilesHandler(svc FilesService) *FilesHandler {
	return &FilesHandler{svc: svc}
}

type FileNodeResponse struct {
	ID               int64             `json:"id"`
	ProjectID        int64             `json:"project_id"`
	Name             string            `json:"name"`
	NodeType         string            `json:"node_type"`
	FileKind         *string           `json:"file_kind"`
	MimeType         *string           `json:"mime_type"`
	CreatedBy        *int64            `json:"created_by"`
	CreatedAt        time.Time         `json:"created_at"`
	UpdatedAt        time.Time         `json:"updated_at"`
	TrashedAt        *time.Time        `json:"trashed_at"`
	ParentID         *int64            `json:"parent_id"`
	Size             *int64            `json:"size,omitempty"`
	ActiveLock       *FileLockResponse `json:"active_lock,omitempty"`
	ProcessingStatus *string           `json:"processing_status,omitempty"`
}

type UserTagResponse struct {
	NodeID    int64     `json:"node_id"`
	Tag       string    `json:"tag"`
	CreatedBy *int64    `json:"created_by"`
	CreatedAt time.Time `json:"created_at"`
}

type FileContentResponse struct {
	SnapshotID  int64      `json:"snapshot_id"`
	SnippetText *string    `json:"snippet_text"`
	AutoTags    []string   `json:"auto_tags"`
	TakenAt     *time.Time `json:"taken_at"`
	CameraModel *string    `json:"camera_model"`
	Latitude    *float64   `json:"latitude"`
	Longitude   *float64   `json:"longitude"`
	CreatedAt   time.Time  `json:"created_at"`
}

type FileNodeDetailsResponse struct {
	ID               int64                `json:"id"`
	ProjectID        int64                `json:"project_id"`
	Name             string               `json:"name"`
	NodeType         string               `json:"node_type"`
	FileKind         *string              `json:"file_kind"`
	MimeType         *string              `json:"mime_type"`
	CreatedBy        *int64               `json:"created_by"`
	CreatedAt        time.Time            `json:"created_at"`
	UpdatedAt        time.Time            `json:"updated_at"`
	TrashedAt        *time.Time           `json:"trashed_at"`
	ParentID         *int64               `json:"parent_id"`
	Path             string               `json:"path"`
	EffectiveRole    string               `json:"effective_role"`
	UserTags         []UserTagResponse    `json:"user_tags"`
	ActiveLock       *FileLockResponse    `json:"active_lock"`
	LatestSnapshot   *SnapshotResponse    `json:"latest_snapshot"`
	Content          *FileContentResponse `json:"content"`
	ProcessingStatus *string              `json:"processing_status"`
}

type createFolderRequest struct {
	Name     string `json:"name"`
	ParentID *int64 `json:"parent_id"`
}

type updateNodeRequest struct {
	Name       *string `json:"name"`
	MoveParent bool    `json:"move_parent"`
	ParentID   *int64  `json:"parent_id"`
}

type addUserTagRequest struct {
	Tag string `json:"tag"`
}

func (h *FilesHandler) ListFolderChildren(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	parentID, err := parseOptionalInt64Query(r, "parent_id")
	if err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	nodes, err := h.svc.ListFolderChildren(r.Context(), actor, projectID, parentID)
	if err != nil {
		WriteError(w, err)
		return
	}

	resp := make([]FileNodeResponse, 0, len(nodes))
	for _, n := range nodes {
		resp = append(resp, toFileNodeResponse(n))
	}
	WriteJSON(w, http.StatusOK, resp)
}

func (h *FilesHandler) CreateFolder(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req createFolderRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	folder, err := h.svc.CreateFolder(r.Context(), actor, appstorage.CreateFolderInput{
		ProjectID: projectID,
		ParentID:  req.ParentID,
		Name:      req.Name,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, toFileNodeResponse(folder))
}

func (h *FilesHandler) ListProjectTrash(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	page := ParsePage(r, 50, 200)

	actor := shared.ActorFromContext(r.Context())
	nodes, err := h.svc.ListTrash(r.Context(), actor, projectID, page)
	if err != nil {
		WriteError(w, err)
		return
	}

	resp := make([]FileNodeResponse, 0, len(nodes))
	for _, n := range nodes {
		resp = append(resp, toFileNodeResponse(n))
	}
	WriteJSON(w, http.StatusOK, resp)
}

func (h *FilesHandler) GetNode(w http.ResponseWriter, r *http.Request) {
	nodeID, err := ParseInt64Param(r, "nodeId")
	if err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	details, err := h.svc.GetNodeDetails(r.Context(), actor, nodeID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, toFileNodeDetailsResponse(details))
}

func (h *FilesHandler) UpdateNode(w http.ResponseWriter, r *http.Request) {
	nodeID, err := ParseInt64Param(r, "nodeId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req updateNodeRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	updated, err := h.svc.UpdateNode(r.Context(), actor, appstorage.UpdateNodeInput{
		NodeID:     nodeID,
		Name:       req.Name,
		MoveParent: req.MoveParent,
		ParentID:   req.ParentID,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, toFileNodeResponse(updated))
}

func (h *FilesHandler) DeleteNodePermanently(w http.ResponseWriter, r *http.Request) {
	nodeID, err := ParseInt64Param(r, "nodeId")
	if err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	if err := h.svc.DeleteNodePermanently(r.Context(), actor, nodeID); err != nil {
		WriteError(w, err)
		return
	}

	WriteNoContent(w)
}

func (h *FilesHandler) TrashNode(w http.ResponseWriter, r *http.Request) {
	nodeID, err := ParseInt64Param(r, "nodeId")
	if err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	trashed, err := h.svc.TrashNode(r.Context(), actor, nodeID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, toFileNodeResponse(trashed))
}

func (h *FilesHandler) RestoreNode(w http.ResponseWriter, r *http.Request) {
	nodeID, err := ParseInt64Param(r, "nodeId")
	if err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	restored, err := h.svc.RestoreNode(r.Context(), actor, nodeID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, toFileNodeResponse(restored))
}

func (h *FilesHandler) AddUserTag(w http.ResponseWriter, r *http.Request) {
	nodeID, err := ParseInt64Param(r, "nodeId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req addUserTagRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	tag, err := h.svc.AddUserTag(r.Context(), actor, nodeID, req.Tag)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, toUserTagResponse(tag))
}

func (h *FilesHandler) RemoveUserTag(w http.ResponseWriter, r *http.Request) {
	nodeID, err := ParseInt64Param(r, "nodeId")
	if err != nil {
		WriteError(w, err)
		return
	}
	rawTag := chi.URLParam(r, "tag")
	tag, err := url.PathUnescape(rawTag)
	if err != nil {
		WriteError(w, &shared.ValidationError{Field: "tag", Message: "invalid tag encoding"})
		return
	}

	actor := shared.ActorFromContext(r.Context())
	if err := h.svc.RemoveUserTag(r.Context(), actor, nodeID, tag); err != nil {
		WriteError(w, err)
		return
	}

	WriteNoContent(w)
}

func parseOptionalInt64Query(r *http.Request, name string) (*int64, error) {
	raw := strings.TrimSpace(r.URL.Query().Get(name))
	if raw == "" {
		return nil, nil
	}
	id, err := strconv.ParseInt(raw, 10, 64)
	if err != nil || id <= 0 {
		return nil, &shared.ValidationError{Field: name, Message: "must be a positive integer"}
	}
	return &id, nil
}

func toFileNodeResponse(n domain.FileNode) FileNodeResponse {
	var fileKind *string
	if n.FileKind != nil {
		s := string(*n.FileKind)
		fileKind = &s
	}
	var activeLock *FileLockResponse
	if n.ActiveLock != nil {
		lr := toFileLockResponse(*n.ActiveLock)
		activeLock = &lr
	}
	var procStatus *string
	if n.ProcessingStatus != nil {
		s := string(*n.ProcessingStatus)
		procStatus = &s
	}
	return FileNodeResponse{
		ID:               n.ID,
		ProjectID:        n.ProjectID,
		Name:             n.Name,
		NodeType:         string(n.NodeType),
		FileKind:         fileKind,
		MimeType:         n.MimeType,
		CreatedBy:        n.CreatedBy,
		CreatedAt:        n.CreatedAt,
		UpdatedAt:        n.UpdatedAt,
		TrashedAt:        n.TrashedAt,
		ParentID:         n.ParentID,
		Size:             n.Size,
		ActiveLock:       activeLock,
		ProcessingStatus: procStatus,
	}
}

func toUserTagResponse(t domain.UserTag) UserTagResponse {
	return UserTagResponse{
		NodeID:    t.NodeID,
		Tag:       t.Tag,
		CreatedBy: t.CreatedBy,
		CreatedAt: t.CreatedAt,
	}
}

func toFileContentResponse(c domain.FileContent) FileContentResponse {
	tags := c.AutoTags
	if tags == nil {
		tags = make([]string, 0)
	}
	return FileContentResponse{
		SnapshotID:  c.SnapshotID,
		SnippetText: c.SnippetText,
		AutoTags:    tags,
		TakenAt:     c.TakenAt,
		CameraModel: c.CameraModel,
		Latitude:    c.Latitude,
		Longitude:   c.Longitude,
		CreatedAt:   c.CreatedAt,
	}
}

func toFileNodeDetailsResponse(d domain.NodeDetails) FileNodeDetailsResponse {
	base := toFileNodeResponse(d.Node)
	tags := make([]UserTagResponse, 0, len(d.UserTags))
	for _, t := range d.UserTags {
		tags = append(tags, toUserTagResponse(t))
	}

	var activeLock *FileLockResponse
	if d.ActiveLock != nil {
		lr := toFileLockResponse(*d.ActiveLock)
		activeLock = &lr
	}

	var latestSnap *SnapshotResponse
	if d.LatestSnapshot != nil {
		sr := toSnapshotResponse(*d.LatestSnapshot)
		latestSnap = &sr
	}

	var content *FileContentResponse
	if d.Content != nil {
		cr := toFileContentResponse(*d.Content)
		content = &cr
	}

	var procStatus *string
	if d.ProcessingStatus != nil {
		s := string(*d.ProcessingStatus)
		procStatus = &s
	}

	return FileNodeDetailsResponse{
		ID:               base.ID,
		ProjectID:        base.ProjectID,
		Name:             base.Name,
		NodeType:         base.NodeType,
		FileKind:         base.FileKind,
		MimeType:         base.MimeType,
		CreatedBy:        base.CreatedBy,
		CreatedAt:        base.CreatedAt,
		UpdatedAt:        base.UpdatedAt,
		TrashedAt:        base.TrashedAt,
		ParentID:         base.ParentID,
		Path:             d.Path,
		EffectiveRole:    string(d.EffectiveRole),
		UserTags:         tags,
		ActiveLock:       activeLock,
		LatestSnapshot:   latestSnap,
		Content:          content,
		ProcessingStatus: procStatus,
	}
}
