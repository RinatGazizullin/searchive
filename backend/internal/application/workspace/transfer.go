package workspace

import (
	"context"
	"errors"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/workspace"
)

type ProjectTransferService struct {
	repo     workspace.Repository
	tx       application.TxManager
	quota    application.QuotaReader
	copier   application.ObjectCopier
	keys     workspace.ObjectKeyGenerator
	activity application.ActivityRecorder
	now      func() time.Time
}

func NewProjectTransferService(
	repo workspace.Repository,
	tx application.TxManager,
	quota application.QuotaReader,
	copier application.ObjectCopier,
	keys workspace.ObjectKeyGenerator,
	activity application.ActivityRecorder,
) *ProjectTransferService {
	return &ProjectTransferService{
		repo:     repo,
		tx:       tx,
		quota:    quota,
		copier:   copier,
		keys:     keys,
		activity: activity,
		now:      time.Now,
	}
}

func (s *ProjectTransferService) ListIncoming(ctx context.Context, actor shared.Actor, status *workspace.TransferStatus) ([]workspace.OwnershipTransfer, error) {
	if !actor.Authenticated {
		return nil, shared.ErrUnauthorized
	}
	if status != nil && !status.Valid() {
		return nil, &shared.ValidationError{Field: "status", Message: "invalid transfer status"}
	}
	return s.repo.ListIncomingOwnershipTransfers(ctx, actor.UserID, status)
}

func (s *ProjectTransferService) Create(ctx context.Context, actor shared.Actor, projectID, toUserID int64) (workspace.OwnershipTransfer, error) {
	if !actor.Authenticated {
		return workspace.OwnershipTransfer{}, shared.ErrUnauthorized
	}
	if toUserID <= 0 {
		return workspace.OwnershipTransfer{}, &shared.ValidationError{Field: "to_user_id", Message: "must be positive"}
	}
	if toUserID == actor.UserID {
		return workspace.OwnershipTransfer{}, &shared.ValidationError{Field: "to_user_id", Message: "cannot transfer project to yourself"}
	}

	project, err := s.repo.GetProjectByID(ctx, projectID)
	if err != nil {
		return workspace.OwnershipTransfer{}, err
	}
	if project.OwnerID != actor.UserID {
		return workspace.OwnershipTransfer{}, shared.ErrForbidden
	}

	recipient, err := s.repo.GetUserStatus(ctx, toUserID)
	if err != nil {
		return workspace.OwnershipTransfer{}, err
	}
	if recipient.IsDisabled {
		return workspace.OwnershipTransfer{}, &shared.ValidationError{Field: "to_user_id", Message: "recipient account is disabled"}
	}

	var transfer workspace.OwnershipTransfer
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		created, err := s.repo.CreateOwnershipTransfer(txCtx, projectID, actor.UserID, toUserID, nil)
		if err != nil {
			return err
		}
		transfer = created
		return s.recordEvent(txCtx, application.ActivityEvent{
			ProjectID:     &projectID,
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{toUserID},
			Action:        "project.ownership_transfer_created",
			Details: marshalDetails(map[string]any{
				"transfer_id":  created.ID,
				"project_name": project.Name,
				"from_user_id": actor.UserID,
				"to_user_id":   toUserID,
			}),
		})
	})
	if err != nil {
		return workspace.OwnershipTransfer{}, err
	}
	return transfer, nil
}

func (s *ProjectTransferService) Decline(ctx context.Context, actor shared.Actor, transferID int64) (workspace.OwnershipTransfer, error) {
	if !actor.Authenticated {
		return workspace.OwnershipTransfer{}, shared.ErrUnauthorized
	}
	transfer, err := s.repo.GetOwnershipTransferByID(ctx, transferID)
	if err != nil {
		return workspace.OwnershipTransfer{}, err
	}
	if transfer.ToUserID != actor.UserID {
		return workspace.OwnershipTransfer{}, shared.ErrForbidden
	}
	if transfer.Status != workspace.TransferStatusPending || !transfer.ExpiresAt.After(s.now()) {
		return workspace.OwnershipTransfer{}, shared.ErrInvalidTransition
	}

	var resolved workspace.OwnershipTransfer
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		res, err := s.repo.ResolveOwnershipTransfer(txCtx, transferID, workspace.TransferStatusDeclined)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrInvalidTransition
			}
			return err
		}
		resolved = res
		return s.recordEvent(txCtx, application.ActivityEvent{
			ProjectID:     &transfer.ProjectID,
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{transfer.FromUserID},
			Action:        "project.ownership_transfer_declined",
			Details: marshalDetails(map[string]any{
				"transfer_id":  transfer.ID,
				"from_user_id": transfer.FromUserID,
				"to_user_id":   transfer.ToUserID,
			}),
		})
	})
	if err != nil {
		return workspace.OwnershipTransfer{}, err
	}
	return resolved, nil
}

func (s *ProjectTransferService) Revoke(ctx context.Context, actor shared.Actor, transferID int64) (workspace.OwnershipTransfer, error) {
	if !actor.Authenticated {
		return workspace.OwnershipTransfer{}, shared.ErrUnauthorized
	}
	transfer, err := s.repo.GetOwnershipTransferByID(ctx, transferID)
	if err != nil {
		return workspace.OwnershipTransfer{}, err
	}
	if transfer.FromUserID != actor.UserID {
		return workspace.OwnershipTransfer{}, shared.ErrForbidden
	}
	if transfer.Status != workspace.TransferStatusPending || !transfer.ExpiresAt.After(s.now()) {
		return workspace.OwnershipTransfer{}, shared.ErrInvalidTransition
	}

	var resolved workspace.OwnershipTransfer
	err = s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		res, err := s.repo.ResolveOwnershipTransfer(txCtx, transferID, workspace.TransferStatusRevoked)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrInvalidTransition
			}
			return err
		}
		resolved = res
		return s.recordEvent(txCtx, application.ActivityEvent{
			ProjectID:     &transfer.ProjectID,
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{transfer.ToUserID},
			Action:        "project.ownership_transfer_revoked",
			Details: marshalDetails(map[string]any{
				"transfer_id":  transfer.ID,
				"from_user_id": transfer.FromUserID,
				"to_user_id":   transfer.ToUserID,
			}),
		})
	})
	if err != nil {
		return workspace.OwnershipTransfer{}, err
	}
	return resolved, nil
}

func (s *ProjectTransferService) Accept(ctx context.Context, actor shared.Actor, transferID int64) (workspace.OwnershipTransfer, error) {
	if !actor.Authenticated {
		return workspace.OwnershipTransfer{}, shared.ErrUnauthorized
	}

	var resolved workspace.OwnershipTransfer
	var transferSnapshot workspace.OwnershipTransfer

	err := s.tx.WithinTransaction(ctx, func(txCtx context.Context) error {
		transfer, err := s.repo.GetOwnershipTransferByID(txCtx, transferID)
		if err != nil {
			return err
		}
		transferSnapshot = transfer

		if transfer.ToUserID != actor.UserID {
			return shared.ErrForbidden
		}
		if transfer.Status != workspace.TransferStatusPending || !transfer.ExpiresAt.After(s.now()) {
			return shared.ErrInvalidTransition
		}

		if err := s.quota.LockUserForQuota(txCtx, transfer.ToUserID); err != nil {
			return err
		}

		project, err := s.repo.GetProjectByID(txCtx, transfer.ProjectID)
		if err != nil {
			return err
		}
		if project.OwnerID != transfer.FromUserID {
			return shared.ErrInvalidTransition
		}

		requiredBytes, err := s.repo.GetProjectStorageBytes(txCtx, transfer.ProjectID)
		if err != nil {
			return err
		}
		quotaSummary, err := s.quota.GetUserQuotaSummary(txCtx, transfer.ToUserID)
		if err != nil {
			return err
		}
		if requiredBytes > quotaSummary.AvailableBytes {
			return &shared.QuotaExceededError{
				OwnerID:   transfer.ToUserID,
				Requested: requiredBytes,
				Available: quotaSummary.AvailableBytes,
			}
		}

		res, err := s.repo.ResolveOwnershipTransfer(txCtx, transfer.ID, workspace.TransferStatusAccepted)
		if err != nil {
			if errors.Is(err, shared.ErrNotFound) {
				return shared.ErrInvalidTransition
			}
			return err
		}

		if _, err := s.repo.UpdateProjectOwner(txCtx, transfer.ProjectID, transfer.ToUserID); err != nil {
			return err
		}

		if err := s.repo.TransferProjectExclusiveBlobs(txCtx, transfer.ProjectID, transfer.ToUserID); err != nil {
			return err
		}

		sharedBlobs, err := s.repo.ListProjectSharedBlobs(txCtx, transfer.ProjectID)
		if err != nil {
			return err
		}
		if len(sharedBlobs) > 0 {
			if s.copier == nil || s.keys == nil {
				return shared.ErrStorageUnavailable
			}
			copiedByOldBlob := make(map[int64]int64, len(sharedBlobs))
			for _, ref := range sharedBlobs {
				newBlobID, exists := copiedByOldBlob[ref.BlobID]
				if !exists {
					dstKey, err := s.keys.GenerateObjectKey("blobs")
					if err != nil {
						return err
					}
					if err := s.copier.CopyObject(txCtx, ref.ObjectKey, dstKey); err != nil {
						return err
					}
					createdBlobID, err := s.repo.CreateBlob(txCtx, workspace.CreateBlobInput{
						OwnerID:   transfer.ToUserID,
						ObjectKey: dstKey,
						Size:      ref.Size,
						Hash:      ref.Hash,
					})
					if err != nil {
						return err
					}
					copiedByOldBlob[ref.BlobID] = createdBlobID
					newBlobID = createdBlobID
				}
				if err := s.repo.SwitchSnapshotBlob(txCtx, ref.SnapshotID, newBlobID); err != nil {
					return err
				}
			}
		}

		if err := s.repo.RemoveProjectMember(txCtx, transfer.ProjectID, transfer.ToUserID); err != nil {
			return err
		}
		if _, err := s.repo.UpsertProjectMember(txCtx, transfer.ProjectID, transfer.FromUserID, shared.RoleRedactor); err != nil {
			return err
		}

		resolved = res
		return s.recordEvent(txCtx, application.ActivityEvent{
			ProjectID:     &transfer.ProjectID,
			UserID:        &actor.UserID,
			TargetUserIDs: []int64{transfer.FromUserID, transfer.ToUserID},
			Action:        "project.ownership_transferred",
			Details: marshalDetails(map[string]any{
				"transfer_id":   transfer.ID,
				"from_user_id":  transfer.FromUserID,
				"to_user_id":    transfer.ToUserID,
				"storage_bytes": requiredBytes,
			}),
		})
	})
	if err != nil {
		var quotaErr *shared.QuotaExceededError
		if errors.As(err, &quotaErr) && transferSnapshot.ID > 0 {
			_ = s.recordEvent(ctx, application.ActivityEvent{
				ProjectID:     &transferSnapshot.ProjectID,
				UserID:        &actor.UserID,
				TargetUserIDs: []int64{transferSnapshot.FromUserID, transferSnapshot.ToUserID},
				Action:        "project.ownership_transfer_quota_exceeded",
				Details: marshalDetails(map[string]any{
					"transfer_id":     transferSnapshot.ID,
					"required_bytes":  quotaErr.Requested,
					"available_bytes": quotaErr.Available,
				}),
			})
		}
		return workspace.OwnershipTransfer{}, err
	}
	return resolved, nil
}

func (s *ProjectTransferService) recordEvent(ctx context.Context, event application.ActivityEvent) error {
	if s.activity == nil {
		return nil
	}
	return s.activity.Record(ctx, event)
}
