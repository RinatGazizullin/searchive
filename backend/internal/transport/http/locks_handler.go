package http

import (
	"context"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

type LocksService interface {
	AcquireLock(ctx context.Context, actor shared.Actor, fileID int64, ttl time.Duration) (domain.FileLock, error)
	ReleaseLock(ctx context.Context, actor shared.Actor, fileID int64) error
	ForceReleaseLock(ctx context.Context, actor shared.Actor, fileID int64) error
}

type LocksHandler struct {
	svc LocksService
}

func NewLocksHandler(svc LocksService) *LocksHandler {
	return &LocksHandler{svc: svc}
}

type acquireLockRequest struct {
	TTLSeconds *int64 `json:"ttl_seconds"`
}

type FileLockResponse struct {
	ID               int64     `json:"id"`
	FileID           int64     `json:"file_id"`
	LockedBy         int64     `json:"locked_by"`
	LockedByUsername string    `json:"locked_by_username"`
	Status           string    `json:"status"`
	CreatedAt        time.Time `json:"created_at"`
	ExpiresAt        time.Time `json:"expires_at"`
}

func (h *LocksHandler) AcquireFileLock(w http.ResponseWriter, r *http.Request) {
	fileID, err := ParseInt64Param(r, "fileId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req acquireLockRequest
	if err := decodeOptionalJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	var ttl time.Duration
	if req.TTLSeconds != nil {
		if *req.TTLSeconds <= 0 {
			WriteError(w, &shared.ValidationError{Field: "ttl_seconds", Message: "must be a positive integer"})
			return
		}
		ttl = time.Duration(*req.TTLSeconds) * time.Second
	}

	actor := shared.ActorFromContext(r.Context())
	lock, err := h.svc.AcquireLock(r.Context(), actor, fileID, ttl)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, toFileLockResponse(lock))
}

func (h *LocksHandler) ReleaseFileLock(w http.ResponseWriter, r *http.Request) {
	fileID, err := ParseInt64Param(r, "fileId")
	if err != nil {
		WriteError(w, err)
		return
	}

	force := false
	if rawForce := strings.TrimSpace(r.URL.Query().Get("force")); rawForce != "" {
		parsed, parseErr := strconv.ParseBool(rawForce)
		if parseErr != nil {
			WriteError(w, &shared.ValidationError{Field: "force", Message: "must be a boolean"})
			return
		}
		force = parsed
	}

	actor := shared.ActorFromContext(r.Context())
	if force {
		err = h.svc.ForceReleaseLock(r.Context(), actor, fileID)
	} else {
		err = h.svc.ReleaseLock(r.Context(), actor, fileID)
	}
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteNoContent(w)
}

func toFileLockResponse(l domain.FileLock) FileLockResponse {
	return FileLockResponse{
		ID:               l.ID,
		FileID:           l.FileID,
		LockedBy:         l.LockedBy,
		LockedByUsername: l.LockedByUsername,
		Status:           string(l.Status),
		CreatedAt:        l.CreatedAt,
		ExpiresAt:        l.ExpiresAt,
	}
}
