package workspace

import (
	"context"
	"errors"
	"testing"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/workspace"
)

func TestProjectTransferAcceptWithExclusiveAndSharedBlobs(t *testing.T) {
	repo := newFakeWorkspaceRepo()
	repo.users[1] = workspace.UserStatus{ID: 1, Username: "owner"}
	repo.users[2] = workspace.UserStatus{ID: 2, Username: "recipient"}

	proj, _ := repo.CreateProject(context.Background(), workspace.CreateProjectInput{
		Name:        "Archive",
		OwnerID:     1,
		ProjectType: workspace.ProjectTypePrivate,
	})
	_, _ = repo.UpsertProjectMember(context.Background(), proj.ID, 2, shared.RoleAdmin)
	repo.storageBytes[proj.ID] = 1024 * 1024
	hashA := "aaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaaa"
	repo.sharedBlobs[proj.ID] = []workspace.SharedBlobRef{
		{SnapshotID: 10, BlobID: 50, ObjectKey: "blobs/shared-a", Size: 4096, Hash: &hashA},
		{SnapshotID: 11, BlobID: 50, ObjectKey: "blobs/shared-a", Size: 4096, Hash: &hashA},
	}

	tx := &fakeTxManager{}
	quota := &fakeQuotaReader{
		summaries: map[int64]application.QuotaSummary{
			2: {TotalCapacity: 10 * 1024 * 1024, UsedBytes: 0, ReservedBytes: 0, AvailableBytes: 10 * 1024 * 1024},
		},
	}
	copier := &fakeObjectCopier{}
	keys := &fakeKeyGen{}
	rec := &fakeActivityRecorder{}

	svc := NewProjectTransferService(repo, tx, quota, copier, keys, rec)
	ownerActor := shared.Actor{UserID: 1, Authenticated: true}
	recipientActor := shared.Actor{UserID: 2, Authenticated: true}

	tr, err := svc.Create(context.Background(), ownerActor, proj.ID, 2)
	if err != nil {
		t.Fatalf("create transfer failed: %v", err)
	}

	accepted, err := svc.Accept(context.Background(), recipientActor, tr.ID)
	if err != nil {
		t.Fatalf("accept transfer failed: %v", err)
	}
	if accepted.Status != workspace.TransferStatusAccepted {
		t.Fatalf("expected status accepted, got %q", accepted.Status)
	}

	updatedProj, _ := repo.GetProjectByID(context.Background(), proj.ID)
	if updatedProj.OwnerID != 2 {
		t.Fatalf("expected new owner 2, got %d", updatedProj.OwnerID)
	}
	if len(quota.locked) != 1 || quota.locked[0] != 2 {
		t.Fatalf("expected LockUserForQuota(2), got %v", quota.locked)
	}
	if repo.exclusiveMovedTo[proj.ID] != 2 {
		t.Fatalf("expected exclusive blobs transferred to 2, got %d", repo.exclusiveMovedTo[proj.ID])
	}
	if len(copier.copies) != 1 {
		t.Fatalf("expected deduplicated 1 object copy for shared blob 50, got %d", len(copier.copies))
	}
	if len(repo.createdBlobs) != 1 || repo.createdBlobs[0].OwnerID != 2 {
		t.Fatalf("expected 1 new blob owned by 2, got %+v", repo.createdBlobs)
	}
	if repo.switchedSnapshots[10] == 0 || repo.switchedSnapshots[10] != repo.switchedSnapshots[11] {
		t.Fatalf("expected both snapshots switched to the same copied blob, got %+v", repo.switchedSnapshots)
	}

	oldOwnerMember, err := repo.GetProjectMember(context.Background(), proj.ID, 1)
	if err != nil || oldOwnerMember.RoleType != shared.RoleRedactor {
		t.Fatalf("expected old owner to become redactor, got %+v err=%v", oldOwnerMember, err)
	}
	if _, err := repo.GetProjectMember(context.Background(), proj.ID, 2); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected new owner removed from project_member, got %v", err)
	}
	if len(rec.events) != 2 || rec.events[1].Action != "project.ownership_transferred" {
		t.Fatalf("expected transfer activity recorded, got %+v", rec.events)
	}
}

func TestProjectTransferAcceptFailsOnInsufficientQuota(t *testing.T) {
	repo := newFakeWorkspaceRepo()
	repo.users[1] = workspace.UserStatus{ID: 1, Username: "owner"}
	repo.users[2] = workspace.UserStatus{ID: 2, Username: "recipient"}
	proj, _ := repo.CreateProject(context.Background(), workspace.CreateProjectInput{
		Name:        "LargeProject",
		OwnerID:     1,
		ProjectType: workspace.ProjectTypePrivate,
	})
	repo.storageBytes[proj.ID] = 5000

	quota := &fakeQuotaReader{
		summaries: map[int64]application.QuotaSummary{
			2: {TotalCapacity: 4000, UsedBytes: 1000, AvailableBytes: 3000},
		},
	}
	rec := &fakeActivityRecorder{}
	svc := NewProjectTransferService(repo, &fakeTxManager{}, quota, &fakeObjectCopier{}, &fakeKeyGen{}, rec)

	tr, err := svc.Create(context.Background(), shared.Actor{UserID: 1, Authenticated: true}, proj.ID, 2)
	if err != nil {
		t.Fatalf("create transfer failed: %v", err)
	}

	_, err = svc.Accept(context.Background(), shared.Actor{UserID: 2, Authenticated: true}, tr.ID)
	var quotaErr *shared.QuotaExceededError
	if !errors.As(err, &quotaErr) {
		t.Fatalf("expected QuotaExceededError, got %v", err)
	}
	if quotaErr.Requested != 5000 || quotaErr.Available != 3000 {
		t.Fatalf("unexpected quota error details: %+v", quotaErr)
	}

	unchangedProj, _ := repo.GetProjectByID(context.Background(), proj.ID)
	if unchangedProj.OwnerID != 1 {
		t.Fatalf("expected owner to remain 1, got %d", unchangedProj.OwnerID)
	}
	if len(rec.events) != 2 || rec.events[1].Action != "project.ownership_transfer_quota_exceeded" {
		t.Fatalf("expected quota exceeded notification recorded, got %+v", rec.events)
	}
}

func TestProjectTransferDeclineAndRevoke(t *testing.T) {
	repo := newFakeWorkspaceRepo()
	repo.users[1] = workspace.UserStatus{ID: 1, Username: "owner"}
	repo.users[2] = workspace.UserStatus{ID: 2, Username: "recipient"}
	proj, _ := repo.CreateProject(context.Background(), workspace.CreateProjectInput{
		Name:        "Docs",
		OwnerID:     1,
		ProjectType: workspace.ProjectTypePrivate,
	})

	svc := NewProjectTransferService(repo, &fakeTxManager{}, &fakeQuotaReader{}, &fakeObjectCopier{}, &fakeKeyGen{}, &fakeActivityRecorder{})
	owner := shared.Actor{UserID: 1, Authenticated: true}
	recipient := shared.Actor{UserID: 2, Authenticated: true}

	tr1, err := svc.Create(context.Background(), owner, proj.ID, 2)
	if err != nil {
		t.Fatalf("create transfer 1 failed: %v", err)
	}
	if _, err := svc.Decline(context.Background(), owner, tr1.ID); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected owner forbidden from declining, got %v", err)
	}
	declined, err := svc.Decline(context.Background(), recipient, tr1.ID)
	if err != nil || declined.Status != workspace.TransferStatusDeclined {
		t.Fatalf("expected declined transfer, got %+v err=%v", declined, err)
	}
	if _, err := svc.Accept(context.Background(), recipient, tr1.ID); !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition accepting declined transfer, got %v", err)
	}

	tr2, err := svc.Create(context.Background(), owner, proj.ID, 2)
	if err != nil {
		t.Fatalf("create transfer 2 failed: %v", err)
	}
	if _, err := svc.Revoke(context.Background(), recipient, tr2.ID); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected recipient forbidden from revoking, got %v", err)
	}
	revoked, err := svc.Revoke(context.Background(), owner, tr2.ID)
	if err != nil || revoked.Status != workspace.TransferStatusRevoked {
		t.Fatalf("expected revoked transfer, got %+v err=%v", revoked, err)
	}
}
