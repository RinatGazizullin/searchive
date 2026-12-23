package storage

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

type InitUploadInput struct {
	ProjectID    int64
	FileName     string
	Size         int64
	ParentID     *int64
	TargetFileID *int64
}

type InitUploadResult struct {
	TicketID  int64
	UploadURL string
	ObjectKey string
	ExpiresAt time.Time
}

type CompleteUploadInput struct {
	TicketID int64
	MimeType *string
	FileKind *domain.FileKind
}

type CompleteUploadResult struct {
	File     domain.FileNode
	Snapshot domain.Snapshot
}

func (s *Service) InitUpload(ctx context.Context, actor shared.Actor, input InitUploadInput) (InitUploadResult, error) {
	if err := s.requireAuthenticated(actor); err != nil {
		return InitUploadResult{}, err
	}
	if err := domain.ValidateNodeName(input.FileName); err != nil {
		return InitUploadResult{}, err
	}
	if input.Size <= 0 {
		return InitUploadResult{}, &shared.ValidationError{Field: "size", Message: "must be positive"}
	}

	project, err := s.repo.GetProjectInfo(ctx, input.ProjectID)
	if err != nil {
		return InitUploadResult{}, err
	}

	if input.TargetFileID != nil {
		if _, err := s.access.RequireNodeRole(ctx, actor, *input.TargetFileID, shared.RoleRedactor); err != nil {
			return InitUploadResult{}, err
		}
		target, err := s.repo.GetNodeByID(ctx, *input.TargetFileID)
		if err != nil {
			return InitUploadResult{}, err
		}
		if target.ProjectID != input.ProjectID {
			return InitUploadResult{}, &shared.ValidationError{Field: "target_file_id", Message: "target file belongs to another project"}
		}
		if target.NodeType != domain.NodeTypeFile {
			return InitUploadResult{}, &shared.ValidationError{Field: "target_file_id", Message: "target must be a file"}
		}
		if err := s.ensureNotTrashedOrInTrashedFolder(ctx, target); err != nil {
			return InitUploadResult{}, err
		}
		if err := s.ensureNoForeignLock(ctx, target.ID, actor.UserID); err != nil {
			return InitUploadResult{}, err
		}
	} else if input.ParentID != nil {
		parent, err := s.repo.GetNodeByID(ctx, *input.ParentID)
		if err != nil {
			return InitUploadResult{}, err
		}
		if parent.ProjectID != input.ProjectID {
			return InitUploadResult{}, &shared.ValidationError{Field: "parent_id", Message: "parent folder belongs to another project"}
		}
		if parent.NodeType != domain.NodeTypeFolder {
			return InitUploadResult{}, &shared.ValidationError{Field: "parent_id", Message: "parent must be a folder"}
		}
		if _, err := s.access.RequireNodeRole(ctx, actor, parent.ID, shared.RoleRedactor); err != nil {
			return InitUploadResult{}, err
		}
		if err := s.ensureNotTrashedOrInTrashedFolder(ctx, parent); err != nil {
			return InitUploadResult{}, err
		}
	} else {
		if _, err := s.access.RequireProjectRole(ctx, actor, input.ProjectID, shared.RoleRedactor); err != nil {
			return InitUploadResult{}, err
		}
	}

	objectKey, err := generateObjectKey(input.ProjectID)
	if err != nil {
		return InitUploadResult{}, err
	}

	expiresAt := s.now().UTC().Add(s.cfg.UploadTicketTTL)
	ticketParentID := input.ParentID
	if input.TargetFileID != nil {
		ticketParentID = nil
	}

	ticket, err := s.repo.CreateUploadTicket(ctx, domain.CreateUploadTicketParams{
		ProjectID:    input.ProjectID,
		ParentID:     ticketParentID,
		TargetFileID: input.TargetFileID,
		UserID:       actor.UserID,
		ExpiresAt:    expiresAt,
		ObjectKey:    objectKey,
		Size:         input.Size,
		FileName:     input.FileName,
	})
	if err != nil {
		if errors.Is(err, shared.ErrQuotaExceeded) {
			return InitUploadResult{}, s.handleQuotaExceeded(ctx, actor, project, input)
		}
		return InitUploadResult{}, err
	}

	presigned, err := s.signer.PresignUpload(ctx, ticket.ObjectKey, ticket.Size, s.cfg.UploadTicketTTL)
	if err != nil {
		_, _ = s.repo.FailUploadTicket(ctx, ticket.ID)
		return InitUploadResult{}, err
	}

	return InitUploadResult{
		TicketID:  ticket.ID,
		UploadURL: presigned.URL,
		ObjectKey: ticket.ObjectKey,
		ExpiresAt: presigned.ExpiresAt,
	}, nil
}

func (s *Service) CompleteUpload(ctx context.Context, actor shared.Actor, input CompleteUploadInput) (CompleteUploadResult, error) {
	if err := s.requireAuthenticated(actor); err != nil {
		return CompleteUploadResult{}, err
	}
	if input.FileKind != nil && !input.FileKind.Valid() {
		return CompleteUploadResult{}, &shared.ValidationError{Field: "file_kind", Message: "invalid file kind"}
	}

	ticket, err := s.repo.GetUploadTicketByID(ctx, input.TicketID)
	if err != nil {
		return CompleteUploadResult{}, err
	}
	if ticket.UserID != actor.UserID {
		return CompleteUploadResult{}, shared.ErrForbidden
	}
	if !ticket.CanCompleteAt(s.now()) {
		return CompleteUploadResult{}, shared.ErrInvalidTransition
	}

	if ticket.TargetFileID != nil {
		if _, err := s.access.RequireNodeRole(ctx, actor, *ticket.TargetFileID, shared.RoleRedactor); err != nil {
			return CompleteUploadResult{}, err
		}
	} else if ticket.ParentID != nil {
		if _, err := s.access.RequireNodeRole(ctx, actor, *ticket.ParentID, shared.RoleRedactor); err != nil {
			return CompleteUploadResult{}, err
		}
	} else {
		if _, err := s.access.RequireProjectRole(ctx, actor, ticket.ProjectID, shared.RoleRedactor); err != nil {
			return CompleteUploadResult{}, err
		}
	}

	project, err := s.repo.GetProjectInfo(ctx, ticket.ProjectID)
	if err != nil {
		return CompleteUploadResult{}, err
	}

	var result CompleteUploadResult
	err = s.withinTx(ctx, func(txCtx context.Context) error {
		var fileNode domain.FileNode
		if ticket.TargetFileID != nil {
			target, err := s.repo.GetNodeByID(txCtx, *ticket.TargetFileID)
			if err != nil {
				return err
			}
			if err := s.ensureNotTrashedOrInTrashedFolder(txCtx, target); err != nil {
				return err
			}
			if err := s.ensureNoForeignLock(txCtx, target.ID, actor.UserID); err != nil {
				return err
			}
			fileNode = target
		} else {
			if ticket.ParentID != nil {
				parent, err := s.repo.GetNodeByID(txCtx, *ticket.ParentID)
				if err != nil {
					return err
				}
				if err := s.ensureNotTrashedOrInTrashedFolder(txCtx, parent); err != nil {
					return err
				}
			}

			var mimeStr string
			if input.MimeType != nil {
				mimeStr = *input.MimeType
			}
			kind := domain.DetectFileKind(ticket.FileName, mimeStr)
			if input.FileKind != nil {
				kind = *input.FileKind
			}
			createdBy := actor.UserID
			created, err := s.repo.CreateNode(txCtx, domain.CreateNodeParams{
				ProjectID: ticket.ProjectID,
				Name:      ticket.FileName,
				NodeType:  domain.NodeTypeFile,
				FileKind:  &kind,
				MimeType:  input.MimeType,
				CreatedBy: &createdBy,
				ParentID:  ticket.ParentID,
			})
			if err != nil {
				return err
			}
			fileNode = created
		}

		if _, err := s.repo.CompleteUploadTicket(txCtx, ticket.ID, &fileNode.ID); err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrInvalidTransition
			}
			return err
		}

		blob, err := s.repo.CreateBlob(txCtx, domain.CreateBlobParams{
			OwnerID:   project.OwnerID,
			ObjectKey: ticket.ObjectKey,
			Size:      ticket.Size,
		})
		if err != nil {
			return err
		}

		modifiedBy := actor.UserID
		snap, err := s.repo.CreateSnapshot(txCtx, domain.CreateSnapshotParams{
			FileID:     fileNode.ID,
			BlobID:     blob.ID,
			Version:    nil,
			ModifiedBy: &modifiedBy,
		})
		if err != nil {
			return err
		}
		snap.Size = blob.Size
		snap.Hash = blob.Hash
		snap.BlobObjectKey = blob.ObjectKey
		if actor.Username != "" {
			u := actor.Username
			snap.ModifiedByUsername = &u
		}

		if _, lockErr := s.repo.ReleaseFileLockByHolder(txCtx, fileNode.ID, actor.UserID); lockErr != nil && !errors.Is(lockErr, shared.ErrNotFound) {
			return lockErr
		}

		result = CompleteUploadResult{
			File:     fileNode,
			Snapshot: snap,
		}
		return nil
	})
	if err != nil {
		return CompleteUploadResult{}, err
	}

	if s.jobNotifier != nil {
		s.jobNotifier.Notify()
	}

	projID := result.File.ProjectID
	fileID := result.File.ID
	uid := actor.UserID
	s.emitEvent("snapshot.created", &projID, &fileID, &uid)

	return result, nil
}

func (s *Service) CancelUpload(ctx context.Context, actor shared.Actor, ticketID int64) error {
	if err := s.requireAuthenticated(actor); err != nil {
		return err
	}

	ticket, err := s.repo.GetUploadTicketByID(ctx, ticketID)
	if err != nil {
		return err
	}
	if ticket.UserID != actor.UserID {
		if _, err := s.access.RequireProjectRole(ctx, actor, ticket.ProjectID, shared.RoleAdmin); err != nil {
			return shared.ErrForbidden
		}
	}

	if _, err := s.repo.FailUploadTicket(ctx, ticketID); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			return shared.ErrInvalidTransition
		}
		return err
	}
	return nil
}

func (s *Service) GetDownloadURL(ctx context.Context, actor shared.Actor, fileID int64, snapshotID *int64) (application.PresignedURL, error) {
	if _, err := s.access.RequireNodeRole(ctx, actor, fileID, shared.RoleViewer); err != nil {
		return application.PresignedURL{}, err
	}

	node, err := s.repo.GetNodeByID(ctx, fileID)
	if err != nil {
		return application.PresignedURL{}, err
	}
	if node.NodeType != domain.NodeTypeFile {
		return application.PresignedURL{}, &shared.ValidationError{Field: "file_id", Message: "target must be a file"}
	}
	if err := s.ensureNotTrashedOrInTrashedFolder(ctx, node); err != nil {
		return application.PresignedURL{}, err
	}

	snap, err := s.resolveSnapshot(ctx, fileID, snapshotID)
	if err != nil {
		return application.PresignedURL{}, err
	}

	return s.signer.PresignDownload(ctx, snap.BlobObjectKey, s.cfg.DownloadURLTTL)
}

func (s *Service) GetPreviewURL(ctx context.Context, actor shared.Actor, fileID int64, snapshotID *int64) (application.PresignedURL, error) {
	if _, err := s.access.RequireNodeRole(ctx, actor, fileID, shared.RoleViewer); err != nil {
		return application.PresignedURL{}, err
	}

	node, err := s.repo.GetNodeByID(ctx, fileID)
	if err != nil {
		return application.PresignedURL{}, err
	}
	if node.NodeType != domain.NodeTypeFile {
		return application.PresignedURL{}, &shared.ValidationError{Field: "file_id", Message: "target must be a file"}
	}
	if err := s.ensureNotTrashedOrInTrashedFolder(ctx, node); err != nil {
		return application.PresignedURL{}, err
	}

	snap, err := s.resolveSnapshot(ctx, fileID, snapshotID)
	if err != nil {
		return application.PresignedURL{}, err
	}
	if !snap.HasPreview() {
		return application.PresignedURL{}, shared.ErrNotFound
	}

	return s.signer.PresignDownload(ctx, *snap.PreviewObjectKey, s.cfg.PreviewURLTTL)
}

func (s *Service) resolveSnapshot(ctx context.Context, fileID int64, snapshotID *int64) (domain.Snapshot, error) {
	if snapshotID != nil {
		snap, err := s.repo.GetSnapshotByID(ctx, *snapshotID)
		if err != nil {
			return domain.Snapshot{}, err
		}
		if snap.FileID != fileID {
			return domain.Snapshot{}, shared.ErrNotFound
		}
		return snap, nil
	}
	return s.repo.GetLatestSnapshotByFileID(ctx, fileID)
}

func (s *Service) handleQuotaExceeded(ctx context.Context, actor shared.Actor, project domain.ProjectInfo, input InitUploadInput) error {
	var available int64
	if s.quotaReader != nil {
		if summary, qErr := s.quotaReader.GetUserQuotaSummary(ctx, project.OwnerID); qErr == nil {
			available = summary.AvailableBytes
		}
	}

	if s.activity != nil && actor.UserID != project.OwnerID {
		details, marshalErr := json.Marshal(map[string]any{
			"project_id":   project.ID,
			"project_name": project.Name,
			"file_name":    input.FileName,
			"requested":    input.Size,
			"available":    available,
			"uploader_id":  actor.UserID,
		})
		if marshalErr == nil {
			projectID := project.ID
			actorID := actor.UserID
			_ = s.activity.Record(ctx, application.ActivityEvent{
				ProjectID:     &projectID,
				FileID:        input.TargetFileID,
				UserID:        &actorID,
				TargetUserIDs: []int64{project.OwnerID},
				Action:        "quota.exceeded",
				Details:       details,
			})
		}
	}

	return &shared.QuotaExceededError{
		OwnerID:   project.OwnerID,
		Requested: input.Size,
		Available: available,
	}
}
