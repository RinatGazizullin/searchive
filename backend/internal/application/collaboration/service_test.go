package collaboration_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	appcollab "github.com/RinatGazizullin/searchive/backend/internal/application/collaboration"
	domaincollab "github.com/RinatGazizullin/searchive/backend/internal/domain/collaboration"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type fakeTxManager struct {
	txCalls int
}

func (f *fakeTxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	f.txCalls++
	return fn(ctx)
}

type fakeRecorder struct {
	events []application.ActivityEvent
}

func (f *fakeRecorder) Record(_ context.Context, event application.ActivityEvent) error {
	f.events = append(f.events, event)
	return nil
}

type fakeAccess struct {
	projectRoles map[int64]shared.Role
	nodeRoles    map[int64]shared.Role
	projectErr   error
	nodeErr      error
}

func (f *fakeAccess) EffectiveProjectRole(_ context.Context, _ shared.Actor, projectID int64) (shared.Role, error) {
	if f.projectErr != nil {
		return "", f.projectErr
	}
	role, ok := f.projectRoles[projectID]
	if !ok {
		return "", shared.ErrAccessDeniedRequestable
	}
	return role, nil
}

func (f *fakeAccess) EffectiveNodeRole(_ context.Context, _ shared.Actor, nodeID int64) (shared.Role, error) {
	if f.nodeErr != nil {
		return "", f.nodeErr
	}
	role, ok := f.nodeRoles[nodeID]
	if !ok {
		return "", shared.ErrAccessDeniedRequestable
	}
	return role, nil
}

func (f *fakeAccess) RequireProjectRole(ctx context.Context, actor shared.Actor, projectID int64, minRole shared.Role) (shared.Role, error) {
	role, err := f.EffectiveProjectRole(ctx, actor, projectID)
	if err != nil {
		return "", err
	}
	if !role.AtLeast(minRole) {
		return "", shared.ErrForbidden
	}
	return role, nil
}

func (f *fakeAccess) RequireNodeRole(ctx context.Context, actor shared.Actor, nodeID int64, minRole shared.Role) (shared.Role, error) {
	role, err := f.EffectiveNodeRole(ctx, actor, nodeID)
	if err != nil {
		return "", err
	}
	if !role.AtLeast(minRole) {
		return "", shared.ErrForbidden
	}
	return role, nil
}

func (f *fakeAccess) RequireSystemRole(_ shared.Actor, _ ...shared.SystemRole) error {
	return nil
}

type fakeCollabRepo struct {
	projects        map[int64]domaincollab.ProjectInfo
	projectAdmins   map[int64][]int64
	nodes           map[int64]domaincollab.NodeInfo
	snapshots       map[int64]domaincollab.SnapshotTarget
	users           map[int64]bool
	invitations     map[int64]domaincollab.Invitation
	accessRequests  map[int64]domaincollab.AccessRequest
	comments        map[int64]domaincollab.FileComment
	lastDeclinedAt  *time.Time
	memberGrants    []string
	nodeGrants      []string
	nextID          int64
	upsertMemberErr error
}

func newFakeCollabRepo() *fakeCollabRepo {
	return &fakeCollabRepo{
		projects:       make(map[int64]domaincollab.ProjectInfo),
		projectAdmins:  make(map[int64][]int64),
		nodes:          make(map[int64]domaincollab.NodeInfo),
		snapshots:      make(map[int64]domaincollab.SnapshotTarget),
		users:          make(map[int64]bool),
		invitations:    make(map[int64]domaincollab.Invitation),
		accessRequests: make(map[int64]domaincollab.AccessRequest),
		comments:       make(map[int64]domaincollab.FileComment),
		nextID:         1,
	}
}

func (r *fakeCollabRepo) GetProjectInfo(_ context.Context, projectID int64) (domaincollab.ProjectInfo, error) {
	p, ok := r.projects[projectID]
	if !ok {
		return domaincollab.ProjectInfo{}, shared.ErrNotFound
	}
	return p, nil
}

func (r *fakeCollabRepo) ListProjectAdminUserIDs(_ context.Context, projectID int64) ([]int64, error) {
	return r.projectAdmins[projectID], nil
}

func (r *fakeCollabRepo) GetNodeInfo(_ context.Context, nodeID int64) (domaincollab.NodeInfo, error) {
	n, ok := r.nodes[nodeID]
	if !ok {
		return domaincollab.NodeInfo{}, shared.ErrNotFound
	}
	return n, nil
}

func (r *fakeCollabRepo) GetSnapshotTarget(_ context.Context, snapshotID int64) (domaincollab.SnapshotTarget, error) {
	s, ok := r.snapshots[snapshotID]
	if !ok {
		return domaincollab.SnapshotTarget{}, shared.ErrNotFound
	}
	return s, nil
}

func (r *fakeCollabRepo) UserExists(_ context.Context, userID int64) (bool, error) {
	return r.users[userID], nil
}

func (r *fakeCollabRepo) CreateInvitation(_ context.Context, params domaincollab.CreateInvitationParams) (domaincollab.Invitation, error) {
	id := r.nextID
	r.nextID++
	inviter := params.InviterID
	inv := domaincollab.Invitation{
		ID:        id,
		ProjectID: params.ProjectID,
		NodeID:    params.NodeID,
		InviterID: &inviter,
		InviteeID: params.InviteeID,
		Role:      params.Role,
		Status:    domaincollab.InvitationStatusPending,
		CreatedAt: time.Now().UTC(),
		ExpiresAt: time.Now().UTC().Add(7 * 24 * time.Hour),
	}
	r.invitations[id] = inv
	return inv, nil
}

func (r *fakeCollabRepo) GetInvitationByID(_ context.Context, id int64) (domaincollab.Invitation, error) {
	inv, ok := r.invitations[id]
	if !ok {
		return domaincollab.Invitation{}, shared.ErrNotFound
	}
	return inv, nil
}

func (r *fakeCollabRepo) UpdateInvitationStatus(_ context.Context, id int64, status domaincollab.InvitationStatus) (domaincollab.Invitation, error) {
	inv, ok := r.invitations[id]
	if !ok || inv.Status != domaincollab.InvitationStatusPending {
		return domaincollab.Invitation{}, shared.ErrNotFound
	}
	inv.Status = status
	r.invitations[id] = inv
	return inv, nil
}

func (r *fakeCollabRepo) ListIncomingInvitations(_ context.Context, inviteeID int64, status *domaincollab.InvitationStatus, _ shared.Page) ([]domaincollab.Invitation, error) {
	var out []domaincollab.Invitation
	for _, inv := range r.invitations {
		if inv.InviteeID != inviteeID {
			continue
		}
		if status != nil && inv.Status != *status {
			continue
		}
		out = append(out, inv)
	}
	return out, nil
}

func (r *fakeCollabRepo) ListProjectInvitations(_ context.Context, projectID int64, status *domaincollab.InvitationStatus, _ shared.Page) ([]domaincollab.Invitation, error) {
	var out []domaincollab.Invitation
	for _, inv := range r.invitations {
		if inv.ProjectID != projectID {
			continue
		}
		if status != nil && inv.Status != *status {
			continue
		}
		out = append(out, inv)
	}
	return out, nil
}

func (r *fakeCollabRepo) UpsertProjectMember(_ context.Context, projectID, userID int64, role shared.Role) error {
	if r.upsertMemberErr != nil {
		return r.upsertMemberErr
	}
	r.memberGrants = append(r.memberGrants, string(role))
	return nil
}

func (r *fakeCollabRepo) UpsertNodeRole(_ context.Context, nodeID, userID int64, role shared.Role) error {
	r.nodeGrants = append(r.nodeGrants, string(role))
	return nil
}

func (r *fakeCollabRepo) CreateAccessRequest(_ context.Context, params domaincollab.CreateAccessRequestParams) (domaincollab.AccessRequest, error) {
	id := r.nextID
	r.nextID++
	req := domaincollab.AccessRequest{
		ID:          id,
		ProjectID:   params.ProjectID,
		NodeID:      params.NodeID,
		RequesterID: params.RequesterID,
		Message:     params.Message,
		Status:      domaincollab.RequestStatusPending,
		CreatedAt:   time.Now().UTC(),
	}
	r.accessRequests[id] = req
	return req, nil
}

func (r *fakeCollabRepo) GetAccessRequestByID(_ context.Context, id int64) (domaincollab.AccessRequest, error) {
	req, ok := r.accessRequests[id]
	if !ok {
		return domaincollab.AccessRequest{}, shared.ErrNotFound
	}
	return req, nil
}

func (r *fakeCollabRepo) GetLatestDeclinedAccessRequestAt(_ context.Context, _ int64, _ *int64, _ int64) (*time.Time, error) {
	return r.lastDeclinedAt, nil
}

func (r *fakeCollabRepo) ApproveAccessRequest(_ context.Context, id int64, grantedRole shared.Role, reviewedBy int64) (domaincollab.AccessRequest, error) {
	req, ok := r.accessRequests[id]
	if !ok || req.Status != domaincollab.RequestStatusPending {
		return domaincollab.AccessRequest{}, shared.ErrNotFound
	}
	now := time.Now().UTC()
	req.Status = domaincollab.RequestStatusApproved
	req.GrantedRole = &grantedRole
	req.ReviewedBy = &reviewedBy
	req.ReviewedAt = &now
	r.accessRequests[id] = req
	return req, nil
}

func (r *fakeCollabRepo) DeclineAccessRequest(_ context.Context, id int64, reviewedBy int64) (domaincollab.AccessRequest, error) {
	req, ok := r.accessRequests[id]
	if !ok || req.Status != domaincollab.RequestStatusPending {
		return domaincollab.AccessRequest{}, shared.ErrNotFound
	}
	now := time.Now().UTC()
	req.Status = domaincollab.RequestStatusDeclined
	req.ReviewedBy = &reviewedBy
	req.ReviewedAt = &now
	r.accessRequests[id] = req
	return req, nil
}

func (r *fakeCollabRepo) ListProjectAccessRequests(_ context.Context, projectID int64, status *domaincollab.RequestStatus, _ shared.Page) ([]domaincollab.AccessRequest, error) {
	var out []domaincollab.AccessRequest
	for _, req := range r.accessRequests {
		if req.ProjectID != projectID {
			continue
		}
		if status != nil && req.Status != *status {
			continue
		}
		out = append(out, req)
	}
	return out, nil
}

func (r *fakeCollabRepo) ListRequesterAccessRequests(_ context.Context, requesterID int64, _ shared.Page) ([]domaincollab.AccessRequest, error) {
	var out []domaincollab.AccessRequest
	for _, req := range r.accessRequests {
		if req.RequesterID == requesterID {
			out = append(out, req)
		}
	}
	return out, nil
}

func (r *fakeCollabRepo) CreateFileComment(_ context.Context, params domaincollab.CreateCommentParams) (domaincollab.FileComment, error) {
	id := r.nextID
	r.nextID++
	author := params.AuthorID
	comment := domaincollab.FileComment{
		ID:         id,
		SnapshotID: params.SnapshotID,
		FileID:     params.FileID,
		AuthorID:   &author,
		Content:    params.Content,
		CreatedAt:  time.Now().UTC(),
	}
	r.comments[id] = comment
	return comment, nil
}

func (r *fakeCollabRepo) GetFileCommentByID(_ context.Context, id int64) (domaincollab.FileComment, error) {
	c, ok := r.comments[id]
	if !ok {
		return domaincollab.FileComment{}, shared.ErrNotFound
	}
	return c, nil
}

func (r *fakeCollabRepo) UpdateFileComment(_ context.Context, id int64, content string) (domaincollab.FileComment, error) {
	c, ok := r.comments[id]
	if !ok {
		return domaincollab.FileComment{}, shared.ErrNotFound
	}
	c.Content = content
	r.comments[id] = c
	return c, nil
}

func (r *fakeCollabRepo) DeleteFileComment(_ context.Context, id int64) error {
	delete(r.comments, id)
	return nil
}

func (r *fakeCollabRepo) ListFileComments(_ context.Context, fileID int64, _ shared.Page) ([]domaincollab.FileComment, error) {
	var out []domaincollab.FileComment
	for _, c := range r.comments {
		if c.FileID == fileID {
			out = append(out, c)
		}
	}
	return out, nil
}

func (r *fakeCollabRepo) ListSnapshotComments(_ context.Context, snapshotID int64) ([]domaincollab.FileComment, error) {
	var out []domaincollab.FileComment
	for _, c := range r.comments {
		if c.SnapshotID == snapshotID {
			out = append(out, c)
		}
	}
	return out, nil
}

func TestInvitationLifecycleProjectAndNode(t *testing.T) {
	repo := newFakeCollabRepo()
	repo.projects[1] = domaincollab.ProjectInfo{ID: 1, OwnerID: 10, Name: "Docs"}
	repo.nodes[100] = domaincollab.NodeInfo{ID: 100, ProjectID: 1, Name: "spec.pdf"}
	repo.users[20] = true

	tx := &fakeTxManager{}
	rec := &fakeRecorder{}
	access := &fakeAccess{projectRoles: map[int64]shared.Role{1: shared.RoleAdmin}}
	svc := appcollab.NewService(repo, tx, access, rec)

	owner := shared.Actor{UserID: 10, Authenticated: true}
	invitee := shared.Actor{UserID: 20, Authenticated: true}

	if _, err := svc.SendInvitation(context.Background(), owner, appcollab.SendInvitationInput{
		ProjectID: 1,
		InviteeID: 10,
		Role:      shared.RoleViewer,
	}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error on self-invite, got %v", err)
	}

	nodeID := int64(100)
	if _, err := svc.SendInvitation(context.Background(), owner, appcollab.SendInvitationInput{
		ProjectID: 1,
		NodeID:    &nodeID,
		InviteeID: 20,
		Role:      shared.RoleAdmin,
	}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error on admin role for node, got %v", err)
	}

	projInv, err := svc.SendInvitation(context.Background(), owner, appcollab.SendInvitationInput{
		ProjectID: 1,
		InviteeID: 20,
		Role:      shared.RoleRedactor,
	})
	if err != nil {
		t.Fatalf("send project invitation failed: %v", err)
	}

	if _, err := svc.AcceptInvitation(context.Background(), owner, projInv.ID); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected forbidden when non-invitee accepts, got %v", err)
	}

	accepted, err := svc.AcceptInvitation(context.Background(), invitee, projInv.ID)
	if err != nil {
		t.Fatalf("accept invitation failed: %v", err)
	}
	if accepted.Status != domaincollab.InvitationStatusAccepted {
		t.Fatalf("expected accepted status, got %s", accepted.Status)
	}
	if len(repo.memberGrants) != 1 || repo.memberGrants[0] != "redactor" {
		t.Fatalf("expected project member grant redactor, got %v", repo.memberGrants)
	}

	if _, err := svc.AcceptInvitation(context.Background(), invitee, projInv.ID); !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("expected invalid transition on double accept, got %v", err)
	}

	nodeInv, err := svc.SendInvitation(context.Background(), owner, appcollab.SendInvitationInput{
		ProjectID: 1,
		NodeID:    &nodeID,
		InviteeID: 20,
		Role:      shared.RoleComment,
	})
	if err != nil {
		t.Fatalf("send node invitation failed: %v", err)
	}
	if _, err := svc.AcceptInvitation(context.Background(), invitee, nodeInv.ID); err != nil {
		t.Fatalf("accept node invitation failed: %v", err)
	}
	if len(repo.nodeGrants) != 1 || repo.nodeGrants[0] != "comment" {
		t.Fatalf("expected node role grant comment, got %v", repo.nodeGrants)
	}

	declineInv, _ := svc.SendInvitation(context.Background(), owner, appcollab.SendInvitationInput{
		ProjectID: 1,
		InviteeID: 20,
		Role:      shared.RoleViewer,
	})
	declined, err := svc.DeclineInvitation(context.Background(), invitee, declineInv.ID)
	if err != nil || declined.Status != domaincollab.InvitationStatusDeclined {
		t.Fatalf("expected declined invitation, got status=%s err=%v", declined.Status, err)
	}

	revokeInv, _ := svc.SendInvitation(context.Background(), owner, appcollab.SendInvitationInput{
		ProjectID: 1,
		InviteeID: 20,
		Role:      shared.RoleViewer,
	})
	revoked, err := svc.RevokeInvitation(context.Background(), owner, revokeInv.ID)
	if err != nil || revoked.Status != domaincollab.InvitationStatusRevoked {
		t.Fatalf("expected revoked invitation, got status=%s err=%v", revoked.Status, err)
	}
	if len(rec.events) != 8 {
		t.Fatalf("expected 8 recorded activity events, got %d", len(rec.events))
	}
}

func TestAccessRequestCooldownAndApproval(t *testing.T) {
	now := time.Date(2026, 12, 21, 14, 0, 0, 0, time.UTC)
	repo := newFakeCollabRepo()
	repo.projects[1] = domaincollab.ProjectInfo{ID: 1, OwnerID: 10, Name: "Private"}
	repo.projectAdmins[1] = []int64{10, 11}
	repo.nodes[50] = domaincollab.NodeInfo{ID: 50, ProjectID: 1, Name: "report.docx"}

	tx := &fakeTxManager{}
	rec := &fakeRecorder{}
	access := &fakeAccess{
		projectRoles: map[int64]shared.Role{},
		nodeRoles:    map[int64]shared.Role{},
	}
	svc := appcollab.NewService(repo, tx, access, rec).WithClock(func() time.Time { return now })

	requester := shared.Actor{UserID: 30, Authenticated: true}
	admin := shared.Actor{UserID: 10, Authenticated: true}

	declinedTwoHoursAgo := now.Add(-2 * time.Hour)
	repo.lastDeclinedAt = &declinedTwoHoursAgo
	_, err := svc.CreateAccessRequest(context.Background(), requester, appcollab.CreateAccessRequestInput{ProjectID: 1})
	var cooldownErr *shared.CooldownError
	if !errors.As(err, &cooldownErr) {
		t.Fatalf("expected CooldownError within 24h, got %v", err)
	}
	if cooldownErr.RetryAfter != 22*time.Hour {
		t.Fatalf("expected 22h retry after, got %v", cooldownErr.RetryAfter)
	}

	declinedYesterday := now.Add(-25 * time.Hour)
	repo.lastDeclinedAt = &declinedYesterday
	msg := "Need access for review"
	created, err := svc.CreateAccessRequest(context.Background(), requester, appcollab.CreateAccessRequestInput{
		ProjectID: 1,
		Message:   &msg,
	})
	if err != nil {
		t.Fatalf("create access request after cooldown failed: %v", err)
	}
	if len(rec.events) != 1 || rec.events[0].Action != "access_request.created" || len(rec.events[0].TargetUserIDs) != 2 {
		t.Fatalf("expected owner+admin notification, got %+v", rec.events)
	}

	access.projectRoles[1] = shared.RoleAdmin
	if _, err := svc.CreateAccessRequest(context.Background(), requester, appcollab.CreateAccessRequestInput{ProjectID: 1}); !errors.Is(err, shared.ErrConflict) {
		t.Fatalf("expected conflict when user already has access, got %v", err)
	}

	approved, err := svc.ApproveAccessRequest(context.Background(), admin, created.ID, shared.RoleComment)
	if err != nil {
		t.Fatalf("approve access request failed: %v", err)
	}
	if approved.Status != domaincollab.RequestStatusApproved || approved.GrantedRole == nil || *approved.GrantedRole != shared.RoleComment {
		t.Fatalf("unexpected approved request: %+v", approved)
	}
	if len(repo.memberGrants) != 1 || repo.memberGrants[0] != "comment" {
		t.Fatalf("expected project member grant comment, got %v", repo.memberGrants)
	}

	access.projectRoles = map[int64]shared.Role{}
	nodeID := int64(50)
	nodeReq, err := svc.CreateAccessRequest(context.Background(), requester, appcollab.CreateAccessRequestInput{
		ProjectID: 1,
		NodeID:    &nodeID,
	})
	if err != nil {
		t.Fatalf("create node access request failed: %v", err)
	}
	access.projectRoles[1] = shared.RoleAdmin
	if _, err := svc.ApproveAccessRequest(context.Background(), admin, nodeReq.ID, shared.RoleAdmin); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error granting admin on node, got %v", err)
	}
	declined, err := svc.DeclineAccessRequest(context.Background(), admin, nodeReq.ID)
	if err != nil || declined.Status != domaincollab.RequestStatusDeclined {
		t.Fatalf("expected declined request, got status=%s err=%v", declined.Status, err)
	}
}

func TestCommentsAuthorizationAndCRUD(t *testing.T) {
	repo := newFakeCollabRepo()
	repo.nodes[77] = domaincollab.NodeInfo{ID: 77, ProjectID: 1, Name: "notes.md"}
	repo.snapshots[500] = domaincollab.SnapshotTarget{SnapshotID: 500, FileID: 77, ProjectID: 1}

	tx := &fakeTxManager{}
	rec := &fakeRecorder{}
	access := &fakeAccess{
		projectRoles: map[int64]shared.Role{},
		nodeRoles:    map[int64]shared.Role{77: shared.RoleViewer},
	}
	svc := appcollab.NewService(repo, tx, access, rec)

	author := shared.Actor{UserID: 5, Authenticated: true}
	otherUser := shared.Actor{UserID: 6, Authenticated: true}
	admin := shared.Actor{UserID: 1, Authenticated: true}

	if _, err := svc.CreateComment(context.Background(), author, 500, "viewer cannot comment"); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected forbidden for viewer creating comment, got %v", err)
	}

	access.nodeRoles[77] = shared.RoleComment
	created, err := svc.CreateComment(context.Background(), author, 500, "  Looks great!  ")
	if err != nil {
		t.Fatalf("create comment failed: %v", err)
	}
	if created.Content != "Looks great!" {
		t.Fatalf("expected trimmed comment content, got %q", created.Content)
	}

	if _, err := svc.UpdateComment(context.Background(), otherUser, created.ID, "hijack"); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected forbidden for non-author non-admin update, got %v", err)
	}

	updated, err := svc.UpdateComment(context.Background(), author, created.ID, "Updated text")
	if err != nil || updated.Content != "Updated text" {
		t.Fatalf("expected author update to succeed, got content=%q err=%v", updated.Content, err)
	}

	access.projectRoles[1] = shared.RoleAdmin
	if err := svc.DeleteComment(context.Background(), admin, created.ID); err != nil {
		t.Fatalf("expected project admin delete to succeed, got %v", err)
	}
	if _, err := repo.GetFileCommentByID(context.Background(), created.ID); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected deleted comment to be gone, got %v", err)
	}
}
