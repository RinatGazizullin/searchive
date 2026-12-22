package collaboration_test

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	appcollab "github.com/RinatGazizullin/searchive/backend/internal/application/collaboration"
	domaincollab "github.com/RinatGazizullin/searchive/backend/internal/domain/collaboration"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

func TestInvitationEdgeCasesAndListing(t *testing.T) {
	now := time.Date(2026, 12, 22, 10, 0, 0, 0, time.UTC)
	repo := newFakeCollabRepo()
	repo.projects[1] = domaincollab.ProjectInfo{ID: 1, OwnerID: 10, Name: "Docs"}
	repo.projects[2] = domaincollab.ProjectInfo{ID: 2, OwnerID: 10, Name: "Other"}
	repo.nodes[200] = domaincollab.NodeInfo{ID: 200, ProjectID: 2, Name: "foreign.pdf"}
	repo.users[20] = true

	access := &fakeAccess{projectRoles: map[int64]shared.Role{1: shared.RoleAdmin}}
	svc := appcollab.NewService(repo, &fakeTxManager{}, access, &fakeRecorder{}).WithClock(func() time.Time { return now })
	ctx := context.Background()

	owner := shared.Actor{UserID: 10, Authenticated: true}
	otherAdmin := shared.Actor{UserID: 11, Authenticated: true}
	invitee := shared.Actor{UserID: 20, Authenticated: true}

	if _, err := svc.SendInvitation(ctx, shared.Actor{}, appcollab.SendInvitationInput{ProjectID: 1, InviteeID: 20, Role: shared.RoleViewer}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized, got %v", err)
	}
	if _, err := svc.SendInvitation(ctx, owner, appcollab.SendInvitationInput{ProjectID: 0, InviteeID: 20, Role: shared.RoleViewer}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for project_id=0, got %v", err)
	}
	if _, err := svc.SendInvitation(ctx, owner, appcollab.SendInvitationInput{ProjectID: 1, InviteeID: 999, Role: shared.RoleViewer}); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected ErrNotFound for unknown invitee, got %v", err)
	}
	if _, err := svc.SendInvitation(ctx, otherAdmin, appcollab.SendInvitationInput{ProjectID: 1, InviteeID: 10, Role: shared.RoleViewer}); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("expected ErrConflict inviting project owner, got %v", err)
	}
	foreignNode := int64(200)
	if _, err := svc.SendInvitation(ctx, owner, appcollab.SendInvitationInput{ProjectID: 1, NodeID: &foreignNode, InviteeID: 20, Role: shared.RoleViewer}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for node belonging to another project, got %v", err)
	}

	inv, err := svc.SendInvitation(ctx, owner, appcollab.SendInvitationInput{ProjectID: 1, InviteeID: 20, Role: shared.RoleComment})
	if err != nil {
		t.Fatalf("SendInvitation failed: %v", err)
	}

	badStatus := domaincollab.InvitationStatus("bogus")
	if _, err := svc.ListIncomingInvitations(ctx, invitee, &badStatus, shared.Page{}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid incoming status, got %v", err)
	}
	if _, err := svc.ListProjectInvitations(ctx, owner, 1, &badStatus, shared.Page{}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid project invitation status, got %v", err)
	}
	incoming, err := svc.ListIncomingInvitations(ctx, invitee, nil, shared.Page{})
	if err != nil || len(incoming) != 1 {
		t.Fatalf("expected 1 incoming invitation, got %+v err=%v", incoming, err)
	}
	projInvs, err := svc.ListProjectInvitations(ctx, owner, 1, nil, shared.Page{})
	if err != nil || len(projInvs) != 1 {
		t.Fatalf("expected 1 project invitation, got %+v err=%v", projInvs, err)
	}

	if _, err := svc.RevokeInvitation(ctx, otherAdmin, inv.ID); err != nil {
		t.Fatalf("expected project admin to revoke invitation, got %v", err)
	}

	inv2, _ := svc.SendInvitation(ctx, owner, appcollab.SendInvitationInput{ProjectID: 1, InviteeID: 20, Role: shared.RoleViewer})
	svc.WithClock(func() time.Time { return now.Add(30 * 24 * time.Hour) })
	if _, err := svc.AcceptInvitation(ctx, invitee, inv2.ID); !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition for expired invitation, got %v", err)
	}
}

func TestAccessRequestsAndCommentsEdgeCases(t *testing.T) {
	repo := newFakeCollabRepo()
	repo.projects[1] = domaincollab.ProjectInfo{ID: 1, OwnerID: 10, Name: "Private"}
	repo.projects[2] = domaincollab.ProjectInfo{ID: 2, OwnerID: 10, Name: "Other"}
	repo.projectAdmins[1] = []int64{10}
	repo.nodes[50] = domaincollab.NodeInfo{ID: 50, ProjectID: 1, Name: "file.pdf"}
	repo.nodes[51] = domaincollab.NodeInfo{ID: 51, ProjectID: 2, Name: "other.pdf"}
	repo.snapshots[500] = domaincollab.SnapshotTarget{SnapshotID: 500, FileID: 50, ProjectID: 1}

	access := &fakeAccess{
		projectRoles: map[int64]shared.Role{},
		nodeRoles:    map[int64]shared.Role{},
	}
	svc := appcollab.NewService(repo, &fakeTxManager{}, access, &fakeRecorder{})
	ctx := context.Background()

	owner := shared.Actor{UserID: 10, Authenticated: true}
	requester := shared.Actor{UserID: 30, Authenticated: true}

	if _, err := svc.CreateAccessRequest(ctx, owner, appcollab.CreateAccessRequestInput{ProjectID: 1}); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("expected ErrConflict when owner requests access, got %v", err)
	}
	longMsg := strings.Repeat("m", domaincollab.MaxAccessRequestMessageLength+1)
	if _, err := svc.CreateAccessRequest(ctx, requester, appcollab.CreateAccessRequestInput{ProjectID: 1, Message: &longMsg}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for oversized message, got %v", err)
	}
	wrongNode := int64(51)
	if _, err := svc.CreateAccessRequest(ctx, requester, appcollab.CreateAccessRequestInput{ProjectID: 1, NodeID: &wrongNode}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for node in wrong project, got %v", err)
	}

	nodeID := int64(50)
	req, err := svc.CreateAccessRequest(ctx, requester, appcollab.CreateAccessRequestInput{ProjectID: 1, NodeID: &nodeID})
	if err != nil {
		t.Fatalf("CreateAccessRequest for node failed: %v", err)
	}
	myReqs, err := svc.ListMyAccessRequests(ctx, requester, shared.Page{})
	if err != nil || len(myReqs) != 1 {
		t.Fatalf("expected 1 requester access request, got %+v err=%v", myReqs, err)
	}

	access.projectRoles[1] = shared.RoleAdmin
	projReqs, err := svc.ListProjectAccessRequests(ctx, owner, 1, nil, shared.Page{})
	if err != nil || len(projReqs) != 1 {
		t.Fatalf("expected 1 project access request, got %+v err=%v", projReqs, err)
	}
	badReqStatus := domaincollab.RequestStatus("bad")
	if _, err := svc.ListProjectAccessRequests(ctx, owner, 1, &badReqStatus, shared.Page{}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for invalid request status, got %v", err)
	}

	if _, err := svc.ApproveAccessRequest(ctx, owner, req.ID, shared.RoleRedactor); err != nil {
		t.Fatalf("ApproveAccessRequest for node failed: %v", err)
	}
	if len(repo.nodeGrants) != 1 || repo.nodeGrants[0] != "redactor" {
		t.Fatalf("expected node grant redactor, got %v", repo.nodeGrants)
	}
	if _, err := svc.ApproveAccessRequest(ctx, owner, req.ID, shared.RoleViewer); !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition on double approve, got %v", err)
	}

	access.nodeRoles[50] = shared.RoleComment
	if _, err := svc.CreateComment(ctx, requester, 500, "   "); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for blank comment, got %v", err)
	}
	hugeComment := strings.Repeat("c", domaincollab.MaxCommentLength+1)
	if _, err := svc.CreateComment(ctx, requester, 500, hugeComment); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected ErrValidation for oversized comment, got %v", err)
	}
	c, err := svc.CreateComment(ctx, requester, 500, "Looks solid")
	if err != nil {
		t.Fatalf("CreateComment failed: %v", err)
	}

	fileComments, err := svc.ListFileComments(ctx, requester, 50, shared.Page{})
	if err != nil || len(fileComments) != 1 || fileComments[0].ID != c.ID {
		t.Fatalf("unexpected ListFileComments: %+v err=%v", fileComments, err)
	}
	snapComments, err := svc.ListSnapshotComments(ctx, requester, 500)
	if err != nil || len(snapComments) != 1 || snapComments[0].ID != c.ID {
		t.Fatalf("unexpected ListSnapshotComments: %+v err=%v", snapComments, err)
	}
	edited, err := svc.UpdateComment(ctx, owner, c.ID, "Moderated text")
	if err != nil || edited.Content != "Moderated text" {
		t.Fatalf("expected project admin edit to succeed, got %+v err=%v", edited, err)
	}
}
