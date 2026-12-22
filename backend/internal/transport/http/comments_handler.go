package http

import (
	"context"
	"net/http"
	"time"

	domaincollab "github.com/RinatGazizullin/searchive/backend/internal/domain/collaboration"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type CommentService interface {
	CreateComment(ctx context.Context, actor shared.Actor, snapshotID int64, content string) (domaincollab.FileComment, error)
	UpdateComment(ctx context.Context, actor shared.Actor, commentID int64, content string) (domaincollab.FileComment, error)
	DeleteComment(ctx context.Context, actor shared.Actor, commentID int64) error
	ListFileComments(ctx context.Context, actor shared.Actor, fileID int64, page shared.Page) ([]domaincollab.FileComment, error)
	ListSnapshotComments(ctx context.Context, actor shared.Actor, snapshotID int64) ([]domaincollab.FileComment, error)
}

type CommentsHandler struct {
	service CommentService
}

func NewCommentsHandler(service CommentService) *CommentsHandler {
	return &CommentsHandler{service: service}
}

type commentContentPayload struct {
	Content string `json:"content"`
}

type fileCommentDTO struct {
	ID              int64     `json:"id"`
	SnapshotID      int64     `json:"snapshot_id"`
	SnapshotVersion int32     `json:"snapshot_version,omitempty"`
	FileID          int64     `json:"file_id"`
	AuthorID        *int64    `json:"author_id"`
	AuthorUsername  *string   `json:"author_username"`
	Content         string    `json:"content"`
	CreatedAt       time.Time `json:"created_at"`
}

func (h *CommentsHandler) ListFileComments(w http.ResponseWriter, r *http.Request) {
	fileID, err := ParseInt64Param(r, "fileId")
	if err != nil {
		WriteError(w, err)
		return
	}
	page := ParsePage(r, 50, 200)
	items, err := h.service.ListFileComments(r.Context(), shared.ActorFromContext(r.Context()), fileID, page)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapCommentsToDTO(items))
}

func (h *CommentsHandler) ListSnapshotComments(w http.ResponseWriter, r *http.Request) {
	snapshotID, err := ParseInt64Param(r, "snapshotId")
	if err != nil {
		WriteError(w, err)
		return
	}
	items, err := h.service.ListSnapshotComments(r.Context(), shared.ActorFromContext(r.Context()), snapshotID)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapCommentsToDTO(items))
}

func (h *CommentsHandler) CreateFileComment(w http.ResponseWriter, r *http.Request) {
	snapshotID, err := ParseInt64Param(r, "snapshotId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var payload commentContentPayload
	if err := DecodeJSON(r, &payload); err != nil {
		WriteError(w, err)
		return
	}
	created, err := h.service.CreateComment(r.Context(), shared.ActorFromContext(r.Context()), snapshotID, payload.Content)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusCreated, mapCommentToDTO(created))
}

func (h *CommentsHandler) UpdateFileComment(w http.ResponseWriter, r *http.Request) {
	commentID, err := ParseInt64Param(r, "commentId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var payload commentContentPayload
	if err := DecodeJSON(r, &payload); err != nil {
		WriteError(w, err)
		return
	}
	updated, err := h.service.UpdateComment(r.Context(), shared.ActorFromContext(r.Context()), commentID, payload.Content)
	if err != nil {
		WriteError(w, err)
		return
	}
	WriteJSON(w, http.StatusOK, mapCommentToDTO(updated))
}

func (h *CommentsHandler) DeleteFileComment(w http.ResponseWriter, r *http.Request) {
	commentID, err := ParseInt64Param(r, "commentId")
	if err != nil {
		WriteError(w, err)
		return
	}
	if err := h.service.DeleteComment(r.Context(), shared.ActorFromContext(r.Context()), commentID); err != nil {
		WriteError(w, err)
		return
	}
	WriteNoContent(w)
}

func mapCommentToDTO(comment domaincollab.FileComment) fileCommentDTO {
	return fileCommentDTO{
		ID:              comment.ID,
		SnapshotID:      comment.SnapshotID,
		SnapshotVersion: comment.SnapshotVersion,
		FileID:          comment.FileID,
		AuthorID:        comment.AuthorID,
		AuthorUsername:  comment.AuthorUsername,
		Content:         comment.Content,
		CreatedAt:       comment.CreatedAt,
	}
}

func mapCommentsToDTO(items []domaincollab.FileComment) []fileCommentDTO {
	out := make([]fileCommentDTO, 0, len(items))
	for _, comment := range items {
		out = append(out, mapCommentToDTO(comment))
	}
	return out
}
