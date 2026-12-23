package storage

import (
	"context"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

func (s *Service) ListVersions(ctx context.Context, actor shared.Actor, fileID int64) ([]domain.Snapshot, error) {
	if _, err := s.access.RequireNodeRole(ctx, actor, fileID, shared.RoleViewer); err != nil {
		return nil, err
	}

	node, err := s.repo.GetNodeByID(ctx, fileID)
	if err != nil {
		return nil, err
	}
	if node.NodeType != domain.NodeTypeFile {
		return nil, &shared.ValidationError{Field: "file_id", Message: "versions are only supported on files"}
	}
	if err := s.ensureNotTrashedOrInTrashedFolder(ctx, node); err != nil {
		return nil, err
	}

	return s.repo.ListFileSnapshots(ctx, fileID)
}

func (s *Service) RestoreVersion(ctx context.Context, actor shared.Actor, fileID, snapshotID int64) (domain.Snapshot, error) {
	if err := s.requireAuthenticated(actor); err != nil {
		return domain.Snapshot{}, err
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, fileID, shared.RoleRedactor); err != nil {
		return domain.Snapshot{}, err
	}

	node, err := s.repo.GetNodeByID(ctx, fileID)
	if err != nil {
		return domain.Snapshot{}, err
	}
	if node.NodeType != domain.NodeTypeFile {
		return domain.Snapshot{}, &shared.ValidationError{Field: "file_id", Message: "versions are only supported on files"}
	}
	if err := s.ensureNotTrashedOrInTrashedFolder(ctx, node); err != nil {
		return domain.Snapshot{}, err
	}

	var restored domain.Snapshot
	err = s.withinTx(ctx, func(txCtx context.Context) error {
		if err := s.ensureNoForeignLock(txCtx, fileID, actor.UserID); err != nil {
			return err
		}

		source, err := s.repo.GetSnapshotByID(txCtx, snapshotID)
		if err != nil {
			return err
		}
		if source.FileID != fileID {
			return shared.ErrNotFound
		}

		modifiedBy := actor.UserID
		created, err := s.repo.CreateSnapshot(txCtx, domain.CreateSnapshotParams{
			FileID:            fileID,
			BlobID:            source.BlobID,
			Version:           nil,
			PreviewObjectKey:  source.PreviewObjectKey,
			FullTextObjectKey: source.FullTextObjectKey,
			ModifiedBy:        &modifiedBy,
		})
		if err != nil {
			return err
		}
		created.Size = source.Size
		created.Hash = source.Hash
		created.BlobObjectKey = source.BlobObjectKey
		if actor.Username != "" {
			u := actor.Username
			created.ModifiedByUsername = &u
		}
		restored = created
		return nil
	})
	if err != nil {
		return domain.Snapshot{}, err
	}

	if s.jobNotifier != nil {
		s.jobNotifier.Notify()
	}

	projID := node.ProjectID
	uid := actor.UserID
	s.emitEvent("snapshot.created", &projID, &fileID, &uid)

	return restored, nil
}
