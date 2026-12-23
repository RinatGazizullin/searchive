package http

import (
	"context"
	"net/http"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

type VersionsService interface {
	ListVersions(ctx context.Context, actor shared.Actor, fileID int64) ([]domain.Snapshot, error)
	RestoreVersion(ctx context.Context, actor shared.Actor, fileID, snapshotID int64) (domain.Snapshot, error)
	GetDownloadURL(ctx context.Context, actor shared.Actor, fileID int64, snapshotID *int64) (application.PresignedURL, error)
	GetPreviewURL(ctx context.Context, actor shared.Actor, fileID int64, snapshotID *int64) (application.PresignedURL, error)
}

type VersionsHandler struct {
	svc VersionsService
}

func NewVersionsHandler(svc VersionsService) *VersionsHandler {
	return &VersionsHandler{svc: svc}
}

type SnapshotResponse struct {
	ID                 int64     `json:"id"`
	FileID             int64     `json:"file_id"`
	BlobID             int64     `json:"blob_id"`
	Version            int32     `json:"version"`
	Size               int64     `json:"size"`
	Hash               *string   `json:"hash"`
	HasPreview         bool      `json:"has_preview"`
	ModifiedAt         time.Time `json:"modified_at"`
	ModifiedBy         *int64    `json:"modified_by"`
	ModifiedByUsername *string   `json:"modified_by_username"`
}

type PresignedURLResponse struct {
	URL       string    `json:"url"`
	ExpiresAt time.Time `json:"expires_at"`
}

func (h *VersionsHandler) ListFileVersions(w http.ResponseWriter, r *http.Request) {
	fileID, err := ParseInt64Param(r, "fileId")
	if err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	versions, err := h.svc.ListVersions(r.Context(), actor, fileID)
	if err != nil {
		WriteError(w, err)
		return
	}

	resp := make([]SnapshotResponse, 0, len(versions))
	for _, v := range versions {
		resp = append(resp, toSnapshotResponse(v))
	}
	WriteJSON(w, http.StatusOK, resp)
}

func (h *VersionsHandler) RestoreFileVersion(w http.ResponseWriter, r *http.Request) {
	fileID, err := ParseInt64Param(r, "fileId")
	if err != nil {
		WriteError(w, err)
		return
	}
	snapshotID, err := ParseInt64Param(r, "snapshotId")
	if err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	snap, err := h.svc.RestoreVersion(r.Context(), actor, fileID, snapshotID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, toSnapshotResponse(snap))
}

func (h *VersionsHandler) GetFileDownloadURL(w http.ResponseWriter, r *http.Request) {
	fileID, err := ParseInt64Param(r, "fileId")
	if err != nil {
		WriteError(w, err)
		return
	}
	snapshotID, err := parseOptionalInt64Query(r, "snapshot_id")
	if err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	presigned, err := h.svc.GetDownloadURL(r.Context(), actor, fileID, snapshotID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, PresignedURLResponse{
		URL:       presigned.URL,
		ExpiresAt: presigned.ExpiresAt,
	})
}

func (h *VersionsHandler) GetFilePreviewURL(w http.ResponseWriter, r *http.Request) {
	fileID, err := ParseInt64Param(r, "fileId")
	if err != nil {
		WriteError(w, err)
		return
	}
	snapshotID, err := parseOptionalInt64Query(r, "snapshot_id")
	if err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	presigned, err := h.svc.GetPreviewURL(r.Context(), actor, fileID, snapshotID)
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusOK, PresignedURLResponse{
		URL:       presigned.URL,
		ExpiresAt: presigned.ExpiresAt,
	})
}

func toSnapshotResponse(s domain.Snapshot) SnapshotResponse {
	return SnapshotResponse{
		ID:                 s.ID,
		FileID:             s.FileID,
		BlobID:             s.BlobID,
		Version:            s.Version,
		Size:               s.Size,
		Hash:               s.Hash,
		HasPreview:         s.HasPreview(),
		ModifiedAt:         s.ModifiedAt,
		ModifiedBy:         s.ModifiedBy,
		ModifiedByUsername: s.ModifiedByUsername,
	}
}
