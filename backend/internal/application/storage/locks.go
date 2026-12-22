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

func (s *Service) AcquireLock(ctx context.Context, actor shared.Actor, fileID int64, ttl time.Duration) (domain.FileLock, error) {
	if err := s.requireAuthenticated(actor); err != nil {
		return domain.FileLock{}, err
	}
	if ttl == 0 {
		ttl = s.cfg.DefaultLockTTL
	}
	if ttl < time.Second || ttl > domain.MaxLockTTL {
		return domain.FileLock{}, &shared.ValidationError{Field: "ttl_seconds", Message: "must be between 1 second and 24 hours"}
	}

	if _, err := s.access.RequireNodeRole(ctx, actor, fileID, shared.RoleRedactor); err != nil {
		return domain.FileLock{}, err
	}

	node, err := s.repo.GetNodeByID(ctx, fileID)
	if err != nil {
		return domain.FileLock{}, err
	}
	if node.NodeType != domain.NodeTypeFile {
		return domain.FileLock{}, &shared.ValidationError{Field: "file_id", Message: "locks are only supported on files"}
	}
	if err := s.ensureNotTrashedOrInTrashedFolder(ctx, node); err != nil {
		return domain.FileLock{}, err
	}

	if _, err := s.repo.AcquireFileLock(ctx, fileID, actor.UserID, ttl); err != nil {
		if errors.Is(err, shared.ErrFileLocked) {
			if active, lockErr := s.repo.GetActiveFileLock(ctx, fileID); lockErr == nil {
				return domain.FileLock{}, active.ToError()
			}
		}
		return domain.FileLock{}, err
	}

	active, err := s.repo.GetActiveFileLock(ctx, fileID)
	if err != nil {
		return domain.FileLock{}, err
	}
	projID := node.ProjectID
	uid := actor.UserID
	s.emitEvent("file.locked", &projID, &fileID, &uid)
	return active, nil
}

func (s *Service) ReleaseLock(ctx context.Context, actor shared.Actor, fileID int64) error {
	if err := s.requireAuthenticated(actor); err != nil {
		return err
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, fileID, shared.RoleRedactor); err != nil {
		return err
	}

	node, err := s.repo.GetNodeByID(ctx, fileID)
	if err != nil {
		return err
	}
	if node.NodeType != domain.NodeTypeFile {
		return &shared.ValidationError{Field: "file_id", Message: "locks are only supported on files"}
	}

	if _, err := s.repo.ReleaseFileLockByHolder(ctx, fileID, actor.UserID); err != nil {
		if errors.Is(err, shared.ErrNotFound) {
			if active, lockErr := s.repo.GetActiveFileLock(ctx, fileID); lockErr == nil && active.IsHeldByOther(actor.UserID, s.now()) {
				return shared.ErrForbidden
			}
		}
		return err
	}
	projID := node.ProjectID
	uid := actor.UserID
	s.emitEvent("file.unlocked", &projID, &fileID, &uid)
	return nil
}

func (s *Service) ForceReleaseLock(ctx context.Context, actor shared.Actor, fileID int64) error {
	if err := s.requireAuthenticated(actor); err != nil {
		return err
	}

	node, err := s.repo.GetNodeByID(ctx, fileID)
	if err != nil {
		return err
	}
	if node.NodeType != domain.NodeTypeFile {
		return &shared.ValidationError{Field: "file_id", Message: "locks are only supported on files"}
	}

	if _, err := s.access.RequireProjectRole(ctx, actor, node.ProjectID, shared.RoleAdmin); err != nil {
		return err
	}

	return s.withinTx(ctx, func(txCtx context.Context) error {
		released, err := s.repo.ForceReleaseFileLock(txCtx, fileID)
		if err != nil {
			return err
		}

		if s.activity != nil && released.LockedBy != actor.UserID {
			details, marshalErr := json.Marshal(map[string]any{
				"file_id":            fileID,
				"file_name":          node.Name,
				"previous_holder_id": released.LockedBy,
				"released_by":        actor.UserID,
			})
			if marshalErr != nil {
				return marshalErr
			}
			projectID := node.ProjectID
			fID := fileID
			actorID := actor.UserID
			if err := s.activity.Record(txCtx, application.ActivityEvent{
				ProjectID:     &projectID,
				FileID:        &fID,
				UserID:        &actorID,
				TargetUserIDs: []int64{released.LockedBy},
				Action:        "lock.force_released",
				Details:       details,
			}); err != nil {
				return err
			}
		}
		return nil
	})
}
