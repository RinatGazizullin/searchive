package storage

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

func TestStorageValidationPermissionAndEdgeCases(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	owner := actorOf(1, "owner")
	editor := actorOf(2, "editor")
	viewer := actorOf(3, "viewer")
	guest := shared.Actor{}

	env.repo.projects[2] = domain.ProjectInfo{ID: 2, OwnerID: 1, Name: "OtherProject"}
	env.access.grantProject(1, 2, shared.RoleAdmin)

	otherFolder, err := env.svc.CreateFolder(ctx, owner, CreateFolderInput{ProjectID: 2, Name: "OtherRoot"})
	if err != nil {
		t.Fatalf("create other folder: %v", err)
	}
	env.access.grantNode(1, otherFolder.ID, shared.RoleAdmin)

	if _, err := env.svc.CreateFolder(ctx, guest, CreateFolderInput{ProjectID: 1, Name: "X"}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest CreateFolder, got %v", err)
	}
	if _, err := env.svc.CreateFolder(ctx, viewer, CreateFolderInput{ProjectID: 1, Name: "X"}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for viewer CreateFolder, got %v", err)
	}
	if _, err := env.svc.CreateFolder(ctx, owner, CreateFolderInput{ProjectID: 1, Name: "bad/name"}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for slash in folder name, got %v", err)
	}
	if _, err := env.svc.CreateFolder(ctx, owner, CreateFolderInput{ProjectID: 1, ParentID: &otherFolder.ID, Name: "Cross"}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for parent in another project, got %v", err)
	}

	folder, err := env.svc.CreateFolder(ctx, owner, CreateFolderInput{ProjectID: 1, Name: "Work"})
	if err != nil {
		t.Fatalf("CreateFolder failed: %v", err)
	}
	env.access.grantNode(1, folder.ID, shared.RoleAdmin)
	env.access.grantNode(2, folder.ID, shared.RoleRedactor)
	env.access.grantNode(3, folder.ID, shared.RoleViewer)

	if _, err := env.svc.CreateFolder(ctx, owner, CreateFolderInput{ProjectID: 1, Name: "Work"}); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("expected ErrConflict for duplicate folder name, got %v", err)
	}

	initRes, err := env.svc.InitUpload(ctx, editor, InitUploadInput{
		ProjectID: 1,
		ParentID:  &folder.ID,
		FileName:  "notes.txt",
		Size:      256,
	})
	if err != nil {
		t.Fatalf("InitUpload failed: %v", err)
	}
	compRes, err := env.svc.CompleteUpload(ctx, editor, CompleteUploadInput{TicketID: initRes.TicketID})
	if err != nil {
		t.Fatalf("CompleteUpload failed: %v", err)
	}
	fileID := compRes.File.ID
	snapID := compRes.Snapshot.ID
	env.access.grantNode(1, fileID, shared.RoleAdmin)
	env.access.grantNode(2, fileID, shared.RoleRedactor)
	env.access.grantNode(3, fileID, shared.RoleViewer)

	if _, err := env.svc.CreateFolder(ctx, owner, CreateFolderInput{ProjectID: 1, ParentID: &fileID, Name: "Child"}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation creating folder under a file, got %v", err)
	}
	if _, err := env.svc.ListFolderChildren(ctx, viewer, 1, &fileID); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation listing children of file, got %v", err)
	}
	if _, err := env.svc.ListFolderChildren(ctx, owner, 1, &otherFolder.ID); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected ErrNotFound listing children of foreign project folder, got %v", err)
	}

	env.repo.jobStatuses[snapID] = domain.JobStatusAcquired
	if _, err := env.svc.AcquireLock(ctx, editor, fileID, time.Hour); err != nil {
		t.Fatalf("AcquireLock failed: %v", err)
	}
	children, err := env.svc.ListFolderChildren(ctx, viewer, 1, &folder.ID)
	if err != nil || len(children) != 1 {
		t.Fatalf("unexpected ListFolderChildren: %+v err=%v", children, err)
	}
	if children[0].Size == nil || *children[0].Size != 256 {
		t.Fatalf("expected enriched file size 256, got %v", children[0].Size)
	}
	if children[0].ProcessingStatus == nil || *children[0].ProcessingStatus != domain.JobStatusAcquired {
		t.Fatalf("expected enriched processing status acquired, got %v", children[0].ProcessingStatus)
	}
	if children[0].ActiveLock == nil || children[0].ActiveLock.LockedBy != 2 {
		t.Fatalf("expected enriched active lock by editor, got %+v", children[0].ActiveLock)
	}

	if _, err := env.svc.RenameNode(ctx, owner, fileID, "renamed.txt"); !errors.Is(err, shared.ErrFileLocked) {
		t.Fatalf("expected ErrFileLocked renaming locked file, got %v", err)
	}
	if _, err := env.svc.MoveNode(ctx, owner, fileID, nil); !errors.Is(err, shared.ErrFileLocked) {
		t.Fatalf("expected ErrFileLocked moving locked file, got %v", err)
	}
	if _, err := env.svc.TrashNode(ctx, owner, fileID); !errors.Is(err, shared.ErrFileLocked) {
		t.Fatalf("expected ErrFileLocked trashing locked file, got %v", err)
	}
	if err := env.svc.DeleteNodePermanently(ctx, owner, fileID); !errors.Is(err, shared.ErrFileLocked) {
		t.Fatalf("expected ErrFileLocked deleting locked file, got %v", err)
	}

	if err := env.svc.ReleaseLock(ctx, editor, fileID); err != nil {
		t.Fatalf("ReleaseLock failed: %v", err)
	}

	if _, err := env.svc.MoveNode(ctx, owner, folder.ID, &folder.ID); !errors.Is(err, shared.ErrHierarchyCycle) {
		t.Fatalf("expected ErrHierarchyCycle moving folder into itself, got %v", err)
	}
	if _, err := env.svc.MoveNode(ctx, owner, fileID, &otherFolder.ID); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation moving file to another project, got %v", err)
	}
	if _, err := env.svc.MoveNode(ctx, owner, folder.ID, &fileID); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation moving folder into a file, got %v", err)
	}
	if _, err := env.svc.UpdateNode(ctx, owner, UpdateNodeInput{NodeID: fileID}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for empty UpdateNode, got %v", err)
	}

	if _, err := env.svc.RestoreNode(ctx, owner, fileID); !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition restoring non-trashed node, got %v", err)
	}
	if _, err := env.svc.ListTrash(ctx, viewer, 1, shared.Page{}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for viewer ListTrash, got %v", err)
	}

	if _, err := env.svc.ListVersions(ctx, viewer, folder.ID); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for ListVersions on folder, got %v", err)
	}
	if _, err := env.svc.RestoreVersion(ctx, owner, folder.ID, snapID); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for RestoreVersion on folder, got %v", err)
	}
	if _, err := env.svc.GetDownloadURL(ctx, viewer, folder.ID, nil); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for GetDownloadURL on folder, got %v", err)
	}
	if _, err := env.svc.GetPreviewURL(ctx, viewer, folder.ID, nil); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for GetPreviewURL on folder, got %v", err)
	}
	if _, err := env.svc.AcquireLock(ctx, owner, folder.ID, time.Hour); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for AcquireLock on folder, got %v", err)
	}
	if _, err := env.svc.AcquireLock(ctx, owner, fileID, 48*time.Hour); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for TTL > 24h, got %v", err)
	}
}

func TestUploadEdgeCasesAndExpiration(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	owner := actorOf(1, "owner")
	editor := actorOf(2, "editor")

	if _, err := env.svc.InitUpload(ctx, editor, InitUploadInput{ProjectID: 1, FileName: "zero.txt", Size: 0}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for zero size upload, got %v", err)
	}

	initRes, err := env.svc.InitUpload(ctx, editor, InitUploadInput{ProjectID: 1, FileName: "doc.pdf", Size: 100})
	if err != nil {
		t.Fatalf("InitUpload failed: %v", err)
	}

	if _, err := env.svc.CompleteUpload(ctx, owner, CompleteUploadInput{TicketID: initRes.TicketID}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden completing another user's ticket, got %v", err)
	}

	badKind := domain.FileKind("executable")
	if _, err := env.svc.CompleteUpload(ctx, editor, CompleteUploadInput{TicketID: initRes.TicketID, FileKind: &badKind}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid file_kind, got %v", err)
	}

	if err := env.svc.CancelUpload(ctx, owner, initRes.TicketID); err != nil {
		t.Fatalf("expected project admin to cancel editor's ticket, got %v", err)
	}

	initExp, err := env.svc.InitUpload(ctx, editor, InitUploadInput{ProjectID: 1, FileName: "late.pdf", Size: 100})
	if err != nil {
		t.Fatalf("InitUpload failed: %v", err)
	}
	env.now = env.now.Add(2 * time.Hour)
	if _, err := env.svc.CompleteUpload(ctx, editor, CompleteUploadInput{TicketID: initExp.TicketID}); !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition for expired ticket, got %v", err)
	}
}
