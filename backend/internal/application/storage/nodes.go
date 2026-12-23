package storage

import (
	"context"
	"errors"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

type CreateFolderInput struct {
	ProjectID int64
	ParentID  *int64
	Name      string
}

type UpdateNodeInput struct {
	NodeID     int64
	Name       *string
	MoveParent bool
	ParentID   *int64
}

func (s *Service) CreateFolder(ctx context.Context, actor shared.Actor, input CreateFolderInput) (domain.FileNode, error) {
	if err := s.requireAuthenticated(actor); err != nil {
		return domain.FileNode{}, err
	}
	if err := domain.ValidateNodeName(input.Name); err != nil {
		return domain.FileNode{}, err
	}

	if input.ParentID != nil {
		parent, err := s.repo.GetNodeByID(ctx, *input.ParentID)
		if err != nil {
			return domain.FileNode{}, err
		}
		if parent.ProjectID != input.ProjectID {
			return domain.FileNode{}, &shared.ValidationError{Field: "parent_id", Message: "parent folder belongs to another project"}
		}
		if parent.NodeType != domain.NodeTypeFolder {
			return domain.FileNode{}, &shared.ValidationError{Field: "parent_id", Message: "parent must be a folder"}
		}
		if _, err := s.access.RequireNodeRole(ctx, actor, parent.ID, shared.RoleRedactor); err != nil {
			return domain.FileNode{}, err
		}
		if err := s.ensureNotTrashedOrInTrashedFolder(ctx, parent); err != nil {
			return domain.FileNode{}, err
		}
	} else {
		if _, err := s.access.RequireProjectRole(ctx, actor, input.ProjectID, shared.RoleRedactor); err != nil {
			return domain.FileNode{}, err
		}
	}

	createdBy := actor.UserID
	created, err := s.repo.CreateNode(ctx, domain.CreateNodeParams{
		ProjectID: input.ProjectID,
		Name:      input.Name,
		NodeType:  domain.NodeTypeFolder,
		CreatedBy: &createdBy,
		ParentID:  input.ParentID,
	})
	if err != nil {
		return domain.FileNode{}, err
	}
	projID := created.ProjectID
	s.emitEvent("folder.created", &projID, nil, &createdBy)
	return created, nil
}

func (s *Service) ListFolderChildren(ctx context.Context, actor shared.Actor, projectID int64, parentID *int64) ([]domain.FileNode, error) {
	if parentID != nil {
		parent, err := s.repo.GetNodeByID(ctx, *parentID)
		if err != nil {
			return nil, err
		}
		if parent.ProjectID != projectID {
			return nil, shared.ErrNotFound
		}
		if parent.NodeType != domain.NodeTypeFolder {
			return nil, &shared.ValidationError{Field: "parent_id", Message: "parent must be a folder"}
		}
		if _, err := s.access.RequireNodeRole(ctx, actor, parent.ID, shared.RoleViewer); err != nil {
			return nil, err
		}
		if err := s.ensureNotTrashedOrInTrashedFolder(ctx, parent); err != nil {
			return nil, err
		}
	} else {
		if _, err := s.access.RequireProjectRole(ctx, actor, projectID, shared.RoleViewer); err != nil {
			return nil, err
		}
	}

	nodes, err := s.repo.ListFolderChildren(ctx, projectID, parentID)
	if err != nil {
		return nil, err
	}

	now := s.now()
	for i := range nodes {
		if nodes[i].NodeType != domain.NodeTypeFile {
			continue
		}
		if lock, lockErr := s.repo.GetActiveFileLock(ctx, nodes[i].ID); lockErr == nil {
			if lock.IsActiveAt(now) {
				lockCopy := lock
				nodes[i].ActiveLock = &lockCopy
			}
		} else if !errors.Is(lockErr, shared.ErrNotFound) {
			return nil, lockErr
		}

		if snap, snapErr := s.repo.GetLatestSnapshotByFileID(ctx, nodes[i].ID); snapErr == nil {
			sz := snap.Size
			nodes[i].Size = &sz
			if status, statusErr := s.repo.GetLatestProcessingJobStatus(ctx, snap.ID); statusErr == nil {
				st := status
				nodes[i].ProcessingStatus = &st
			} else if !errors.Is(statusErr, shared.ErrNotFound) {
				return nil, statusErr
			}
		} else if !errors.Is(snapErr, shared.ErrNotFound) {
			return nil, snapErr
		}
	}

	return nodes, nil
}

func (s *Service) GetNodeDetails(ctx context.Context, actor shared.Actor, nodeID int64) (domain.NodeDetails, error) {
	role, err := s.access.RequireNodeRole(ctx, actor, nodeID, shared.RoleViewer)
	if err != nil {
		return domain.NodeDetails{}, err
	}

	node, err := s.repo.GetNodeByID(ctx, nodeID)
	if err != nil {
		return domain.NodeDetails{}, err
	}

	path, err := s.repo.GetFilePath(ctx, nodeID)
	if err != nil {
		return domain.NodeDetails{}, err
	}

	tags, err := s.repo.ListNodeUserTags(ctx, nodeID)
	if err != nil {
		return domain.NodeDetails{}, err
	}
	if tags == nil {
		tags = make([]domain.UserTag, 0)
	}

	details := domain.NodeDetails{
		Node:          node,
		Path:          path,
		EffectiveRole: role,
		UserTags:      tags,
	}

	if node.NodeType == domain.NodeTypeFile {
		if lock, lockErr := s.repo.GetActiveFileLock(ctx, nodeID); lockErr == nil {
			if lock.IsActiveAt(s.now()) {
				details.ActiveLock = &lock
			}
		} else if !errors.Is(lockErr, shared.ErrNotFound) {
			return domain.NodeDetails{}, lockErr
		}

		if snap, snapErr := s.repo.GetLatestSnapshotByFileID(ctx, nodeID); snapErr == nil {
			details.LatestSnapshot = &snap

			if content, contentErr := s.repo.GetFileContentBySnapshotID(ctx, snap.ID); contentErr == nil {
				details.Content = &content
			} else if !errors.Is(contentErr, shared.ErrNotFound) {
				return domain.NodeDetails{}, contentErr
			}

			if status, statusErr := s.repo.GetLatestProcessingJobStatus(ctx, snap.ID); statusErr == nil {
				details.ProcessingStatus = &status
			} else if !errors.Is(statusErr, shared.ErrNotFound) {
				return domain.NodeDetails{}, statusErr
			}
		} else if !errors.Is(snapErr, shared.ErrNotFound) {
			return domain.NodeDetails{}, snapErr
		}
	}

	return details, nil
}

func (s *Service) RenameNode(ctx context.Context, actor shared.Actor, nodeID int64, newName string) (domain.FileNode, error) {
	if err := s.requireAuthenticated(actor); err != nil {
		return domain.FileNode{}, err
	}
	if err := domain.ValidateNodeName(newName); err != nil {
		return domain.FileNode{}, err
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, nodeID, shared.RoleRedactor); err != nil {
		return domain.FileNode{}, err
	}

	var updated domain.FileNode
	err := s.withinTx(ctx, func(txCtx context.Context) error {
		node, err := s.repo.GetNodeByID(txCtx, nodeID)
		if err != nil {
			return err
		}
		if err := s.ensureNotTrashedOrInTrashedFolder(txCtx, node); err != nil {
			return err
		}
		if node.NodeType == domain.NodeTypeFile {
			if err := s.ensureNoForeignLock(txCtx, node.ID, actor.UserID); err != nil {
				return err
			}
		}
		updated, err = s.repo.RenameNode(txCtx, nodeID, newName)
		if err != nil {
			return err
		}
		if updated.NodeType == domain.NodeTypeFile {
			if err := s.repo.RebuildLatestSnapshotSearchVector(txCtx, updated.ID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.FileNode{}, err
	}
	projID := updated.ProjectID
	var fID *int64
	if updated.NodeType == domain.NodeTypeFile {
		id := updated.ID
		fID = &id
	}
	uid := actor.UserID
	s.emitEvent("file.updated", &projID, fID, &uid)
	return updated, nil
}

func (s *Service) MoveNode(ctx context.Context, actor shared.Actor, nodeID int64, newParentID *int64) (domain.FileNode, error) {
	if err := s.requireAuthenticated(actor); err != nil {
		return domain.FileNode{}, err
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, nodeID, shared.RoleRedactor); err != nil {
		return domain.FileNode{}, err
	}

	node, err := s.repo.GetNodeByID(ctx, nodeID)
	if err != nil {
		return domain.FileNode{}, err
	}
	if err := s.ensureNotTrashedOrInTrashedFolder(ctx, node); err != nil {
		return domain.FileNode{}, err
	}
	if node.NodeType == domain.NodeTypeFile {
		if err := s.ensureNoForeignLock(ctx, node.ID, actor.UserID); err != nil {
			return domain.FileNode{}, err
		}
	}

	if newParentID != nil {
		if *newParentID == nodeID {
			return domain.FileNode{}, shared.ErrHierarchyCycle
		}
		dest, err := s.repo.GetNodeByID(ctx, *newParentID)
		if err != nil {
			return domain.FileNode{}, err
		}
		if dest.ProjectID != node.ProjectID {
			return domain.FileNode{}, &shared.ValidationError{Field: "parent_id", Message: "destination folder belongs to another project"}
		}
		if dest.NodeType != domain.NodeTypeFolder {
			return domain.FileNode{}, &shared.ValidationError{Field: "parent_id", Message: "destination must be a folder"}
		}
		if _, err := s.access.RequireNodeRole(ctx, actor, dest.ID, shared.RoleRedactor); err != nil {
			return domain.FileNode{}, err
		}
		if err := s.ensureNotTrashedOrInTrashedFolder(ctx, dest); err != nil {
			return domain.FileNode{}, err
		}
		if node.NodeType == domain.NodeTypeFolder {
			if err := s.checkHierarchyCycle(ctx, node.ID, dest); err != nil {
				return domain.FileNode{}, err
			}
		}
	} else {
		if _, err := s.access.RequireProjectRole(ctx, actor, node.ProjectID, shared.RoleRedactor); err != nil {
			return domain.FileNode{}, err
		}
	}

	var moved domain.FileNode
	err = s.withinTx(ctx, func(txCtx context.Context) error {
		var moveErr error
		moved, moveErr = s.repo.MoveNode(txCtx, nodeID, newParentID)
		return moveErr
	})
	if err != nil {
		return domain.FileNode{}, err
	}
	return moved, nil
}

func (s *Service) UpdateNode(ctx context.Context, actor shared.Actor, input UpdateNodeInput) (domain.FileNode, error) {
	if input.Name == nil && !input.MoveParent {
		return domain.FileNode{}, &shared.ValidationError{Message: "at least one of name or move_parent must be provided"}
	}

	var updated domain.FileNode
	err := s.withinTx(ctx, func(txCtx context.Context) error {
		var err error
		if input.MoveParent {
			updated, err = s.MoveNode(txCtx, actor, input.NodeID, input.ParentID)
			if err != nil {
				return err
			}
		}
		if input.Name != nil {
			updated, err = s.RenameNode(txCtx, actor, input.NodeID, *input.Name)
			if err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.FileNode{}, err
	}
	projID := updated.ProjectID
	var fID *int64
	if updated.NodeType == domain.NodeTypeFile {
		id := updated.ID
		fID = &id
	}
	uid := actor.UserID
	s.emitEvent("file.updated", &projID, fID, &uid)
	return updated, nil
}

func (s *Service) TrashNode(ctx context.Context, actor shared.Actor, nodeID int64) (domain.FileNode, error) {
	if err := s.requireAuthenticated(actor); err != nil {
		return domain.FileNode{}, err
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, nodeID, shared.RoleRedactor); err != nil {
		return domain.FileNode{}, err
	}

	node, err := s.repo.GetNodeByID(ctx, nodeID)
	if err != nil {
		return domain.FileNode{}, err
	}
	if err := s.ensureNotTrashedOrInTrashedFolder(ctx, node); err != nil {
		return domain.FileNode{}, err
	}
	if node.NodeType == domain.NodeTypeFile {
		if err := s.ensureNoForeignLock(ctx, node.ID, actor.UserID); err != nil {
			return domain.FileNode{}, err
		}
	}

	var trashed domain.FileNode
	err = s.withinTx(ctx, func(txCtx context.Context) error {
		var trashErr error
		trashed, trashErr = s.repo.TrashNode(txCtx, nodeID)
		return trashErr
	})
	if err != nil {
		return domain.FileNode{}, err
	}
	projID := trashed.ProjectID
	id := trashed.ID
	uid := actor.UserID
	s.emitEvent("file.trashed", &projID, &id, &uid)
	return trashed, nil
}

func (s *Service) ListTrash(ctx context.Context, actor shared.Actor, projectID int64, page shared.Page) ([]domain.FileNode, error) {
	if err := s.requireAuthenticated(actor); err != nil {
		return nil, err
	}
	if _, err := s.access.RequireProjectRole(ctx, actor, projectID, shared.RoleRedactor); err != nil {
		return nil, err
	}
	return s.repo.ListTrashedNodes(ctx, projectID, page.Normalize(50, 200))
}

func (s *Service) RestoreNode(ctx context.Context, actor shared.Actor, nodeID int64) (domain.FileNode, error) {
	if err := s.requireAuthenticated(actor); err != nil {
		return domain.FileNode{}, err
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, nodeID, shared.RoleRedactor); err != nil {
		return domain.FileNode{}, err
	}

	node, err := s.repo.GetNodeByID(ctx, nodeID)
	if err != nil {
		return domain.FileNode{}, err
	}
	if !node.IsTrashed() {
		return domain.FileNode{}, shared.ErrInvalidTransition
	}
	if err := s.ensureNoTrashedAncestor(ctx, nodeID); err != nil {
		return domain.FileNode{}, err
	}

	var restored domain.FileNode
	err = s.withinTx(ctx, func(txCtx context.Context) error {
		var restoreErr error
		restored, restoreErr = s.repo.RestoreNode(txCtx, nodeID)
		return restoreErr
	})
	if err != nil {
		return domain.FileNode{}, err
	}
	projID := restored.ProjectID
	id := restored.ID
	uid := actor.UserID
	s.emitEvent("file.restored", &projID, &id, &uid)
	return restored, nil
}

func (s *Service) DeleteNodePermanently(ctx context.Context, actor shared.Actor, nodeID int64) error {
	if err := s.requireAuthenticated(actor); err != nil {
		return err
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, nodeID, shared.RoleRedactor); err != nil {
		return err
	}

	node, err := s.repo.GetNodeByID(ctx, nodeID)
	if err != nil {
		return err
	}
	if err := s.ensureNoTrashedAncestor(ctx, nodeID); err != nil {
		return err
	}
	if node.NodeType == domain.NodeTypeFile {
		if err := s.ensureNoForeignLock(ctx, node.ID, actor.UserID); err != nil {
			return err
		}
	}

	if err := s.withinTx(ctx, func(txCtx context.Context) error {
		return s.repo.DeleteNode(txCtx, nodeID)
	}); err != nil {
		return err
	}
	projID := node.ProjectID
	id := node.ID
	uid := actor.UserID
	s.emitEvent("file.deleted", &projID, &id, &uid)
	return nil
}

func (s *Service) AddUserTag(ctx context.Context, actor shared.Actor, nodeID int64, tag string) (domain.UserTag, error) {
	if err := s.requireAuthenticated(actor); err != nil {
		return domain.UserTag{}, err
	}
	cleanTag, err := domain.ValidateTag(tag)
	if err != nil {
		return domain.UserTag{}, err
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, nodeID, shared.RoleRedactor); err != nil {
		return domain.UserTag{}, err
	}

	var result domain.UserTag
	var projID int64
	err = s.withinTx(ctx, func(txCtx context.Context) error {
		node, err := s.repo.GetNodeByID(txCtx, nodeID)
		if err != nil {
			return err
		}
		projID = node.ProjectID
		if err := s.ensureNotTrashedOrInTrashedFolder(txCtx, node); err != nil {
			return err
		}
		createdBy := actor.UserID
		result, err = s.repo.AddUserTag(txCtx, nodeID, cleanTag, &createdBy)
		if err != nil {
			return err
		}
		if node.NodeType == domain.NodeTypeFile {
			if err := s.repo.RebuildLatestSnapshotSearchVector(txCtx, nodeID); err != nil {
				return err
			}
		}
		return nil
	})
	if err != nil {
		return domain.UserTag{}, err
	}
	uid := actor.UserID
	s.emitEvent("file.tag_added", &projID, &nodeID, &uid)
	return result, nil
}

func (s *Service) RemoveUserTag(ctx context.Context, actor shared.Actor, nodeID int64, tag string) error {
	if err := s.requireAuthenticated(actor); err != nil {
		return err
	}
	cleanTag, err := domain.ValidateTag(tag)
	if err != nil {
		return err
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, nodeID, shared.RoleRedactor); err != nil {
		return err
	}

	var projID int64
	if err := s.withinTx(ctx, func(txCtx context.Context) error {
		node, err := s.repo.GetNodeByID(txCtx, nodeID)
		if err != nil {
			return err
		}
		projID = node.ProjectID
		if err := s.ensureNotTrashedOrInTrashedFolder(txCtx, node); err != nil {
			return err
		}
		if err := s.repo.RemoveUserTag(txCtx, nodeID, cleanTag); err != nil {
			return err
		}
		if node.NodeType == domain.NodeTypeFile {
			if err := s.repo.RebuildLatestSnapshotSearchVector(txCtx, nodeID); err != nil {
				return err
			}
		}
		return nil
	}); err != nil {
		return err
	}
	uid := actor.UserID
	s.emitEvent("file.tag_removed", &projID, &nodeID, &uid)
	return nil
}

func (s *Service) checkHierarchyCycle(ctx context.Context, movingFolderID int64, dest domain.FileNode) error {
	curr := dest
	for depth := 0; depth < maxAncestorWalkDepth && curr.ParentID != nil; depth++ {
		if *curr.ParentID == movingFolderID {
			return shared.ErrHierarchyCycle
		}
		next, err := s.repo.GetNodeByID(ctx, *curr.ParentID)
		if err != nil {
			return err
		}
		curr = next
	}
	return nil
}
