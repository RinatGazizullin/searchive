package moderation_test

import (
	"context"
	"errors"
	"strings"
	"testing"

	appmod "github.com/RinatGazizullin/searchive/backend/internal/application/moderation"
	domainmod "github.com/RinatGazizullin/searchive/backend/internal/domain/moderation"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func TestModerationValidationRestoreAndAdminOverride(t *testing.T) {
	repo := newFakeModRepo()
	repo.projects[1] = domainmod.ProjectTarget{ID: 1, OwnerID: 77, IsPublic: false}
	repo.projects[2] = domainmod.ProjectTarget{ID: 2, OwnerID: 88, IsPublic: true}
	repo.files[10] = domainmod.FileTarget{ID: 10, ProjectID: 1, Trashed: true}
	repo.snapshots[50] = domainmod.SnapshotTarget{ID: 50, FileID: 10, ProjectID: 1}

	access := &fakeModAccess{projectRole: shared.RoleViewer}
	svc := appmod.NewService(repo, &fakeModTx{}, access, &fakeModRecorder{})
	ctx := context.Background()

	member := shared.Actor{UserID: 55, SystemRole: shared.SystemRoleUser, Authenticated: true}
	mod := shared.Actor{UserID: 2, SystemRole: shared.SystemRoleModerator, Authenticated: true}
	admin := shared.Actor{UserID: 1, SystemRole: shared.SystemRoleAdmin, Authenticated: true}

	if _, err := svc.CreateReport(ctx, member, appmod.CreateReportInput{Reason: domainmod.Reason("unknown")}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid reason, got %v", err)
	}
	if _, err := svc.CreateReport(ctx, member, appmod.CreateReportInput{Reason: domainmod.ReasonSpam}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation when all targets nil, got %v", err)
	}
	wrongProj := int64(2)
	snapID := int64(50)
	if _, err := svc.CreateReport(ctx, member, appmod.CreateReportInput{ProjectID: &wrongProj, SnapshotID: &snapID, Reason: domainmod.ReasonSpam}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for mismatched snapshot project_id, got %v", err)
	}

	fileID := int64(10)
	rep, err := svc.CreateReport(ctx, member, appmod.CreateReportInput{FileID: &fileID, Reason: domainmod.ReasonViolence})
	if err != nil {
		t.Fatalf("expected member to report private file, got %v", err)
	}

	if _, err := svc.ListQueue(ctx, mod, domainmod.Status("bad"), nil, shared.Page{}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid queue status, got %v", err)
	}
	badReason := domainmod.Reason("bad")
	if _, err := svc.ListQueue(ctx, mod, domainmod.StatusPending, &badReason, shared.Page{}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid queue reason, got %v", err)
	}
	cr := domainmod.ReasonViolence
	filtered, err := svc.ListQueue(ctx, mod, domainmod.StatusPending, &cr, shared.Page{})
	if err != nil || len(filtered) != 1 || filtered[0].ID != rep.ID {
		t.Fatalf("unexpected filtered queue: %+v err=%v", filtered, err)
	}

	if _, err := svc.ClaimReport(ctx, mod, rep.ID); err != nil {
		t.Fatalf("ClaimReport failed: %v", err)
	}
	if _, err := svc.ClaimReport(ctx, mod, rep.ID); !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition on double claim, got %v", err)
	}

	tooLongRes := strings.Repeat("r", domainmod.MaxResolutionTextLength+1)
	if _, err := svc.ResolveReport(ctx, admin, rep.ID, appmod.ResolveReportInput{
		Decision:   domainmod.DecisionDismissed,
		Resolution: &tooLongRes,
	}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for oversized resolution, got %v", err)
	}

	resolved, err := svc.ResolveReport(ctx, admin, rep.ID, appmod.ResolveReportInput{
		Decision:          domainmod.DecisionActionTaken,
		ResolutionActions: []domainmod.Action{domainmod.ActionContentRestored},
	})
	if err != nil || resolved.Status != domainmod.StatusClosed {
		t.Fatalf("admin override resolve failed: %+v err=%v", resolved, err)
	}
	if len(repo.restoredFiles) != 1 || repo.restoredFiles[0] != 10 {
		t.Fatalf("expected file 10 restored, got %v", repo.restoredFiles)
	}

	if _, err := svc.ResolveReport(ctx, admin, rep.ID, appmod.ResolveReportInput{Decision: domainmod.DecisionDismissed}); !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition re-resolving closed report, got %v", err)
	}

	proj1 := int64(1)
	repProj, err := svc.CreateReport(ctx, member, appmod.CreateReportInput{ProjectID: &proj1, Reason: domainmod.ReasonOther})
	if err != nil {
		t.Fatalf("create project report failed: %v", err)
	}
	if _, err := svc.ResolveReport(ctx, admin, repProj.ID, appmod.ResolveReportInput{
		Decision:          domainmod.DecisionActionTaken,
		ResolutionActions: []domainmod.Action{domainmod.ActionContentRestored},
	}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for ActionContentRestored on project report, got %v", err)
	}
	if repo.projects[1].IsPublic {
		t.Fatal("private project 1 must never become public via moderation")
	}
}

func TestModerationNodeSharedReportAndBanProtections(t *testing.T) {
	repo := newFakeModRepo()
	repo.projects[1] = domainmod.ProjectTarget{ID: 1, OwnerID: 100, IsPublic: false}
	repo.projects[2] = domainmod.ProjectTarget{ID: 2, OwnerID: 1, IsPublic: true}
	repo.files[10] = domainmod.FileTarget{ID: 10, ProjectID: 1}
	repo.files[20] = domainmod.FileTarget{ID: 20, ProjectID: 2}
	repo.userRoles[1] = shared.SystemRoleAdmin
	repo.userRoles[100] = shared.SystemRoleAdmin

	access := &fakeModAccess{
		projectErr: shared.ErrForbidden,
		nodeRole:   shared.RoleViewer,
	}
	svc := appmod.NewService(repo, &fakeModTx{}, access, &fakeModRecorder{})
	ctx := context.Background()

	nodeSharedUser := shared.Actor{UserID: 55, SystemRole: shared.SystemRoleUser, Authenticated: true}
	mod := shared.Actor{UserID: 2, SystemRole: shared.SystemRoleModerator, Authenticated: true}
	admin := shared.Actor{UserID: 1, SystemRole: shared.SystemRoleAdmin, Authenticated: true}

	p1 := int64(1)
	if _, err := svc.CreateReport(ctx, nodeSharedUser, appmod.CreateReportInput{ProjectID: &p1, Reason: domainmod.ReasonSpam}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden reporting private project without project role, got %v", err)
	}

	f10 := int64(10)
	repAdminOwned, err := svc.CreateReport(ctx, nodeSharedUser, appmod.CreateReportInput{FileID: &f10, Reason: domainmod.ReasonSpam})
	if err != nil {
		t.Fatalf("expected node-shared user to report private file, got %v", err)
	}

	if _, err := svc.ResolveReport(ctx, mod, repAdminOwned.ID, appmod.ResolveReportInput{
		Decision:          domainmod.DecisionActionTaken,
		ResolutionActions: []domainmod.Action{domainmod.ActionAuthorBanned},
	}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation preventing ban of system admin, got %v", err)
	}
	if len(repo.disabledUsers) != 0 {
		t.Fatalf("system admin must not be disabled, got %v", repo.disabledUsers)
	}

	f20 := int64(20)
	repSelf, err := svc.CreateReport(ctx, nodeSharedUser, appmod.CreateReportInput{FileID: &f20, Reason: domainmod.ReasonOther})
	if err != nil {
		t.Fatalf("create self report failed: %v", err)
	}
	if _, err := svc.ResolveReport(ctx, admin, repSelf.ID, appmod.ResolveReportInput{
		Decision:          domainmod.DecisionActionTaken,
		ResolutionActions: []domainmod.Action{domainmod.ActionAuthorBanned},
	}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation preventing self-ban, got %v", err)
	}
}
