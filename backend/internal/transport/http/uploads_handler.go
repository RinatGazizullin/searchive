package http

import (
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"time"

	appstorage "github.com/RinatGazizullin/searchive/backend/internal/application/storage"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

type UploadsService interface {
	InitUpload(ctx context.Context, actor shared.Actor, input appstorage.InitUploadInput) (appstorage.InitUploadResult, error)
	CompleteUpload(ctx context.Context, actor shared.Actor, input appstorage.CompleteUploadInput) (appstorage.CompleteUploadResult, error)
	CancelUpload(ctx context.Context, actor shared.Actor, ticketID int64) error
}

type UploadsHandler struct {
	svc UploadsService
}

func NewUploadsHandler(svc UploadsService) *UploadsHandler {
	return &UploadsHandler{svc: svc}
}

type initUploadRequest struct {
	FileName     string `json:"file_name"`
	Size         int64  `json:"size"`
	ParentID     *int64 `json:"parent_id"`
	TargetFileID *int64 `json:"target_file_id"`
}

type InitUploadResponse struct {
	TicketID  int64     `json:"ticket_id"`
	UploadURL string    `json:"upload_url"`
	ObjectKey string    `json:"object_key"`
	ExpiresAt time.Time `json:"expires_at"`
}

type completeUploadRequest struct {
	MimeType *string `json:"mime_type"`
	FileKind *string `json:"file_kind"`
}

type CompleteUploadResponse struct {
	File     FileNodeResponse `json:"file"`
	Snapshot SnapshotResponse `json:"snapshot"`
}

func (h *UploadsHandler) InitUpload(w http.ResponseWriter, r *http.Request) {
	projectID, err := ParseInt64Param(r, "projectId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req initUploadRequest
	if err := DecodeJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	res, err := h.svc.InitUpload(r.Context(), actor, appstorage.InitUploadInput{
		ProjectID:    projectID,
		FileName:     req.FileName,
		Size:         req.Size,
		ParentID:     req.ParentID,
		TargetFileID: req.TargetFileID,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, InitUploadResponse{
		TicketID:  res.TicketID,
		UploadURL: res.UploadURL,
		ObjectKey: res.ObjectKey,
		ExpiresAt: res.ExpiresAt,
	})
}

func (h *UploadsHandler) CompleteUpload(w http.ResponseWriter, r *http.Request) {
	ticketID, err := ParseInt64Param(r, "ticketId")
	if err != nil {
		WriteError(w, err)
		return
	}
	var req completeUploadRequest
	if err := decodeOptionalJSON(r, &req); err != nil {
		WriteError(w, err)
		return
	}

	var fileKind *domain.FileKind
	if req.FileKind != nil {
		k := domain.FileKind(*req.FileKind)
		fileKind = &k
	}

	actor := shared.ActorFromContext(r.Context())
	res, err := h.svc.CompleteUpload(r.Context(), actor, appstorage.CompleteUploadInput{
		TicketID: ticketID,
		MimeType: req.MimeType,
		FileKind: fileKind,
	})
	if err != nil {
		WriteError(w, err)
		return
	}

	WriteJSON(w, http.StatusCreated, CompleteUploadResponse{
		File:     toFileNodeResponse(res.File),
		Snapshot: toSnapshotResponse(res.Snapshot),
	})
}

func (h *UploadsHandler) CancelUpload(w http.ResponseWriter, r *http.Request) {
	ticketID, err := ParseInt64Param(r, "ticketId")
	if err != nil {
		WriteError(w, err)
		return
	}

	actor := shared.ActorFromContext(r.Context())
	if err := h.svc.CancelUpload(r.Context(), actor, ticketID); err != nil {
		WriteError(w, err)
		return
	}

	WriteNoContent(w)
}

func decodeOptionalJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return nil
	}
	dec := json.NewDecoder(io.LimitReader(r.Body, maxJSONBodyBytes))
	dec.DisallowUnknownFields()
	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return nil
		}
		return &shared.ValidationError{Message: "invalid JSON body"}
	}
	if err := dec.Decode(&struct{}{}); err != io.EOF {
		return &shared.ValidationError{Message: "unexpected trailing data in JSON body"}
	}
	return nil
}
