package workspace

import (
	"context"
	"errors"
	"fmt"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/workspace"
)

type fakeTxManager struct {
	calls int
}

func (f *fakeTxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	f.calls++
	return fn(ctx)
}

type fakeActivityRecorder struct {
	events []application.ActivityEvent
}

func (r *fakeActivityRecorder) Record(_ context.Context, event application.ActivityEvent) error {
	r.events = append(r.events, event)
	return nil
}

type fakeQuotaReader struct {
	summaries map[int64]application.QuotaSummary
	locked    []int64
}

func (q *fakeQuotaReader) GetUserQuotaSummary(_ context.Context, userID int64) (application.QuotaSummary, error) {
	return q.summaries[userID], nil
}

func (q *fakeQuotaReader) LockUserForQuota(_ context.Context, userID int64) error {
	q.locked = append(q.locked, userID)
	return nil
}

type fakeObjectCopier struct {
	copies [][2]string
	err    error
}

func (c *fakeObjectCopier) CopyObject(_ context.Context, srcKey, dstKey string) error {
	if c.err != nil {
		return c.err
	}
	c.copies = append(c.copies, [2]string{srcKey, dstKey})
	return nil
}

type fakeKeyGen struct {
	seq int
}

func (g *fakeKeyGen) GenerateObjectKey(prefix string) (string, error) {
	g.seq++
	return fmt.Sprintf("%s/copied-%d", prefix, g.seq), nil
}

type memberKey struct {
	projectID int64
	userID    int64
}

type nodeRoleKey struct {
	nodeID int64
	userID int64
}

type fakeWorkspaceRepo struct {
	nextProjectID     int64
	nextTransferID    int64
	nextBlobID        int64
	users             map[int64]workspace.UserStatus
	projects          map[int64]workspace.Project
	members           map[memberKey]workspace.ProjectMember
	nodes             map[int64]workspace.NodeSummary
	nodeRoles         map[nodeRoleKey]workspace.NodeRole
	transfers         map[int64]workspace.OwnershipTransfer
	storageBytes      map[int64]int64
	sharedBlobs       map[int64][]workspace.SharedBlobRef
	reportedProjects  map[int64]bool
	exclusiveMovedTo  map[int64]int64
	createdBlobs      []workspace.CreateBlobInput
	switchedSnapshots map[int64]int64
}

func newFakeWorkspaceRepo() *fakeWorkspaceRepo {
	return &fakeWorkspaceRepo{
		nextProjectID:     1,
		nextTransferID:    1,
		nextBlobID:        100,
		users:             make(map[int64]workspace.UserStatus),
		projects:          make(map[int64]workspace.Project),
		members:           make(map[memberKey]workspace.ProjectMember),
		nodes:             make(map[int64]workspace.NodeSummary),
		nodeRoles:         make(map[nodeRoleKey]workspace.NodeRole),
		transfers:         make(map[int64]workspace.OwnershipTransfer),
		storageBytes:      make(map[int64]int64),
		sharedBlobs:       make(map[int64][]workspace.SharedBlobRef),
		reportedProjects:  make(map[int64]bool),
		exclusiveMovedTo:  make(map[int64]int64),
		switchedSnapshots: make(map[int64]int64),
	}
}

func (r *fakeWorkspaceRepo) CreateProject(_ context.Context, input workspace.CreateProjectInput) (workspace.Project, error) {
	for _, p := range r.projects {
		if p.OwnerID == input.OwnerID && p.Name == input.Name {
			return workspace.Project{}, shared.ErrConflict
		}
	}
	id := r.nextProjectID
	r.nextProjectID++
	p := workspace.Project{
		ID:          id,
		Name:        input.Name,
		Description: input.Description,
		OwnerID:     input.OwnerID,
		CreatedAt:   time.Now().UTC(),
		ProjectType: input.ProjectType,
	}
	r.projects[id] = p
	return p, nil
}

func (r *fakeWorkspaceRepo) GetProjectByID(_ context.Context, id int64) (workspace.Project, error) {
	p, ok := r.projects[id]
	if !ok {
		return workspace.Project{}, shared.ErrNotFound
	}
	return p, nil
}

func (r *fakeWorkspaceRepo) UpdateProject(_ context.Context, input workspace.UpdateProjectInput) (workspace.Project, error) {
	p, ok := r.projects[input.ID]
	if !ok {
		return workspace.Project{}, shared.ErrNotFound
	}
	if input.Name != nil {
		p.Name = *input.Name
	}
	if input.UpdateDescription {
		p.Description = input.Description
	}
	if input.ProjectType != nil {
		p.ProjectType = *input.ProjectType
	}
	r.projects[input.ID] = p
	return p, nil
}

func (r *fakeWorkspaceRepo) DeleteProject(_ context.Context, id int64) error {
	delete(r.projects, id)
	return nil
}

func (r *fakeWorkspaceRepo) ListUserOwnedProjects(_ context.Context, ownerID int64, _ shared.Page) ([]workspace.ProjectListItem, error) {
	out := make([]workspace.ProjectListItem, 0)
	for _, p := range r.projects {
		if p.OwnerID == ownerID {
			out = append(out, workspace.ProjectListItem{Project: p})
		}
	}
	return out, nil
}

func (r *fakeWorkspaceRepo) ListUserMemberProjects(_ context.Context, userID int64, _ shared.Page) ([]workspace.ProjectListItem, error) {
	out := make([]workspace.ProjectListItem, 0)
	for k, m := range r.members {
		if k.userID == userID {
			p := r.projects[k.projectID]
			role := m.RoleType
			joined := m.JoinedAt
			out = append(out, workspace.ProjectListItem{Project: p, RoleType: &role, JoinedAt: &joined})
		}
	}
	return out, nil
}

func (r *fakeWorkspaceRepo) ListPublicProjects(_ context.Context, _ shared.Page) ([]workspace.ProjectListItem, error) {
	out := make([]workspace.ProjectListItem, 0)
	for _, p := range r.projects {
		if p.ProjectType == workspace.ProjectTypePublic {
			ownerName := r.users[p.OwnerID].Username
			out = append(out, workspace.ProjectListItem{Project: p, OwnerUsername: &ownerName})
		}
	}
	return out, nil
}

func (r *fakeWorkspaceRepo) GetEffectiveProjectRole(_ context.Context, projectID, userID int64) (shared.Role, error) {
	p, ok := r.projects[projectID]
	if !ok {
		return "", shared.ErrNotFound
	}
	if p.OwnerID == userID {
		return shared.RoleAdmin, nil
	}
	var best shared.Role
	if m, ok := r.members[memberKey{projectID: projectID, userID: userID}]; ok {
		best = m.RoleType
	}
	if p.ProjectType == workspace.ProjectTypePublic && shared.RoleViewer.Rank() > best.Rank() {
		best = shared.RoleViewer
	}
	if best == "" {
		return "", shared.ErrNotFound
	}
	return best, nil
}

func (r *fakeWorkspaceRepo) GetEffectiveNodeRole(_ context.Context, nodeID, userID int64) (shared.Role, error) {
	node, ok := r.nodes[nodeID]
	if !ok {
		return "", shared.ErrNotFound
	}
	p, ok := r.projects[node.ProjectID]
	if !ok {
		return "", shared.ErrNotFound
	}
	if p.OwnerID == userID {
		return shared.RoleAdmin, nil
	}
	var best shared.Role
	if m, ok := r.members[memberKey{projectID: node.ProjectID, userID: userID}]; ok {
		if m.RoleType.Rank() > best.Rank() {
			best = m.RoleType
		}
	}
	if nr, ok := r.nodeRoles[nodeRoleKey{nodeID: nodeID, userID: userID}]; ok {
		if nr.RoleType.Rank() > best.Rank() {
			best = nr.RoleType
		}
	}
	if p.ProjectType == workspace.ProjectTypePublic && shared.RoleViewer.Rank() > best.Rank() {
		best = shared.RoleViewer
	}
	if best == "" {
		return "", shared.ErrNotFound
	}
	return best, nil
}

func (r *fakeWorkspaceRepo) GetNodeSummary(_ context.Context, nodeID int64) (workspace.NodeSummary, error) {
	n, ok := r.nodes[nodeID]
	if !ok {
		return workspace.NodeSummary{}, shared.ErrNotFound
	}
	return n, nil
}

func (r *fakeWorkspaceRepo) HasAbuseReportForProject(_ context.Context, projectID int64) (bool, error) {
	return r.reportedProjects[projectID], nil
}

func (r *fakeWorkspaceRepo) ListProjectMembers(_ context.Context, projectID int64) ([]workspace.ProjectMember, error) {
	out := make([]workspace.ProjectMember, 0)
	for k, m := range r.members {
		if k.projectID == projectID {
			out = append(out, m)
		}
	}
	return out, nil
}

func (r *fakeWorkspaceRepo) GetProjectMember(_ context.Context, projectID, userID int64) (workspace.ProjectMember, error) {
	m, ok := r.members[memberKey{projectID: projectID, userID: userID}]
	if !ok {
		return workspace.ProjectMember{}, shared.ErrNotFound
	}
	return m, nil
}

func (r *fakeWorkspaceRepo) UpsertProjectMember(_ context.Context, projectID, userID int64, role shared.Role) (workspace.ProjectMember, error) {
	u := r.users[userID]
	m := workspace.ProjectMember{
		ProjectID: projectID,
		UserID:    userID,
		Username:  u.Username,
		RoleType:  role,
		JoinedAt:  time.Now().UTC(),
	}
	r.members[memberKey{projectID: projectID, userID: userID}] = m
	return m, nil
}

func (r *fakeWorkspaceRepo) UpdateProjectMemberRole(_ context.Context, projectID, userID int64, role shared.Role) (workspace.ProjectMember, error) {
	k := memberKey{projectID: projectID, userID: userID}
	m, ok := r.members[k]
	if !ok {
		return workspace.ProjectMember{}, shared.ErrNotFound
	}
	m.RoleType = role
	r.members[k] = m
	return m, nil
}

func (r *fakeWorkspaceRepo) RemoveProjectMember(_ context.Context, projectID, userID int64) error {
	delete(r.members, memberKey{projectID: projectID, userID: userID})
	return nil
}

func (r *fakeWorkspaceRepo) ListNodeRoles(_ context.Context, nodeID int64) ([]workspace.NodeRole, error) {
	out := make([]workspace.NodeRole, 0)
	for k, nr := range r.nodeRoles {
		if k.nodeID == nodeID {
			out = append(out, nr)
		}
	}
	return out, nil
}

func (r *fakeWorkspaceRepo) ListUserSharedNodes(_ context.Context, userID int64) ([]workspace.SharedNode, error) {
	out := make([]workspace.SharedNode, 0)
	for k, nr := range r.nodeRoles {
		if k.userID != userID {
			continue
		}
		node := r.nodes[k.nodeID]
		proj := r.projects[node.ProjectID]
		owner := r.users[proj.OwnerID]
		out = append(out, workspace.SharedNode{
			NodeID:        k.nodeID,
			ProjectID:     node.ProjectID,
			ProjectName:   proj.Name,
			OwnerUsername: owner.Username,
			NodeName:      node.Name,
			NodeType:      "file",
			RoleType:      nr.RoleType,
			JoinedAt:      nr.JoinedAt,
		})
	}
	return out, nil
}

func (r *fakeWorkspaceRepo) GetNodeRole(_ context.Context, nodeID, userID int64) (workspace.NodeRole, error) {
	nr, ok := r.nodeRoles[nodeRoleKey{nodeID: nodeID, userID: userID}]
	if !ok {
		return workspace.NodeRole{}, shared.ErrNotFound
	}
	return nr, nil
}

func (r *fakeWorkspaceRepo) UpsertNodeRole(_ context.Context, nodeID, userID int64, role shared.Role) (workspace.NodeRole, error) {
	u := r.users[userID]
	nr := workspace.NodeRole{
		NodeID:   nodeID,
		UserID:   userID,
		Username: u.Username,
		RoleType: role,
		JoinedAt: time.Now().UTC(),
	}
	r.nodeRoles[nodeRoleKey{nodeID: nodeID, userID: userID}] = nr
	return nr, nil
}

func (r *fakeWorkspaceRepo) DeleteNodeRole(_ context.Context, nodeID, userID int64) error {
	delete(r.nodeRoles, nodeRoleKey{nodeID: nodeID, userID: userID})
	return nil
}

func (r *fakeWorkspaceRepo) GetUserStatus(_ context.Context, userID int64) (workspace.UserStatus, error) {
	u, ok := r.users[userID]
	if !ok {
		return workspace.UserStatus{}, shared.ErrNotFound
	}
	return u, nil
}

func (r *fakeWorkspaceRepo) GetProjectStorageBytes(_ context.Context, projectID int64) (int64, error) {
	return r.storageBytes[projectID], nil
}

func (r *fakeWorkspaceRepo) CreateOwnershipTransfer(_ context.Context, projectID, fromUserID, toUserID int64, expiresAt *time.Time) (workspace.OwnershipTransfer, error) {
	for _, tr := range r.transfers {
		if tr.ProjectID == projectID && tr.Status == workspace.TransferStatusPending {
			return workspace.OwnershipTransfer{}, shared.ErrConflict
		}
	}
	id := r.nextTransferID
	r.nextTransferID++
	now := time.Now().UTC()
	exp := now.Add(7 * 24 * time.Hour)
	if expiresAt != nil {
		exp = *expiresAt
	}
	tr := workspace.OwnershipTransfer{
		ID:         id,
		ProjectID:  projectID,
		FromUserID: fromUserID,
		ToUserID:   toUserID,
		Status:     workspace.TransferStatusPending,
		CreatedAt:  now,
		ExpiresAt:  exp,
	}
	r.transfers[id] = tr
	return tr, nil
}

func (r *fakeWorkspaceRepo) GetOwnershipTransferByID(_ context.Context, id int64) (workspace.OwnershipTransfer, error) {
	tr, ok := r.transfers[id]
	if !ok {
		return workspace.OwnershipTransfer{}, shared.ErrNotFound
	}
	return tr, nil
}

func (r *fakeWorkspaceRepo) ListIncomingOwnershipTransfers(_ context.Context, toUserID int64, status *workspace.TransferStatus) ([]workspace.OwnershipTransfer, error) {
	out := make([]workspace.OwnershipTransfer, 0)
	for _, tr := range r.transfers {
		if tr.ToUserID != toUserID {
			continue
		}
		if status != nil && tr.Status != *status {
			continue
		}
		out = append(out, tr)
	}
	return out, nil
}

func (r *fakeWorkspaceRepo) ResolveOwnershipTransfer(_ context.Context, id int64, status workspace.TransferStatus) (workspace.OwnershipTransfer, error) {
	tr, ok := r.transfers[id]
	if !ok || tr.Status != workspace.TransferStatusPending || !tr.ExpiresAt.After(time.Now().UTC()) {
		return workspace.OwnershipTransfer{}, shared.ErrNotFound
	}
	now := time.Now().UTC()
	tr.Status = status
	tr.ResolvedAt = &now
	r.transfers[id] = tr
	return tr, nil
}

func (r *fakeWorkspaceRepo) UpdateProjectOwner(_ context.Context, projectID, newOwnerID int64) (workspace.Project, error) {
	p, ok := r.projects[projectID]
	if !ok {
		return workspace.Project{}, shared.ErrNotFound
	}
	p.OwnerID = newOwnerID
	r.projects[projectID] = p
	return p, nil
}

func (r *fakeWorkspaceRepo) TransferProjectExclusiveBlobs(_ context.Context, projectID, newOwnerID int64) error {
	r.exclusiveMovedTo[projectID] = newOwnerID
	return nil
}

func (r *fakeWorkspaceRepo) ListProjectSharedBlobs(_ context.Context, projectID int64) ([]workspace.SharedBlobRef, error) {
	return r.sharedBlobs[projectID], nil
}

func (r *fakeWorkspaceRepo) CreateBlob(_ context.Context, input workspace.CreateBlobInput) (int64, error) {
	id := r.nextBlobID
	r.nextBlobID++
	r.createdBlobs = append(r.createdBlobs, input)
	return id, nil
}

func (r *fakeWorkspaceRepo) SwitchSnapshotBlob(_ context.Context, snapshotID, newBlobID int64) error {
	r.switchedSnapshots[snapshotID] = newBlobID
	return nil
}

func TestAuthorizationServiceSEC1SEC2UC4(t *testing.T) {
	repo := newFakeWorkspaceRepo()
	repo.users[1] = workspace.UserStatus{ID: 1, Username: "owner"}
	repo.users[2] = workspace.UserStatus{ID: 2, Username: "member"}
	repo.users[3] = workspace.UserStatus{ID: 3, Username: "outsider"}
	repo.users[4] = workspace.UserStatus{ID: 4, Username: "nodeuser"}

	priv, _ := repo.CreateProject(context.Background(), workspace.CreateProjectInput{
		Name:        "Private",
		OwnerID:     1,
		ProjectType: workspace.ProjectTypePrivate,
	})
	pub, _ := repo.CreateProject(context.Background(), workspace.CreateProjectInput{
		Name:        "Public",
		OwnerID:     1,
		ProjectType: workspace.ProjectTypePublic,
	})
	_, _ = repo.UpsertProjectMember(context.Background(), priv.ID, 2, shared.RoleComment)
	repo.nodes[10] = workspace.NodeSummary{ID: 10, ProjectID: priv.ID, Name: "doc.pdf"}
	repo.nodes[11] = workspace.NodeSummary{ID: 11, ProjectID: pub.ID, Name: "readme.md"}
	_, _ = repo.UpsertNodeRole(context.Background(), 10, 4, shared.RoleRedactor)

	authz := NewAuthorizationService(repo)
	guest := shared.Actor{}
	owner := shared.Actor{UserID: 1, SystemRole: shared.SystemRoleUser, Authenticated: true}
	member := shared.Actor{UserID: 2, SystemRole: shared.SystemRoleUser, Authenticated: true}
	outsider := shared.Actor{UserID: 3, SystemRole: shared.SystemRoleUser, Authenticated: true}
	nodeUser := shared.Actor{UserID: 4, SystemRole: shared.SystemRoleUser, Authenticated: true}

	role, err := authz.EffectiveProjectRole(context.Background(), guest, pub.ID)
	if err != nil || role != shared.RoleViewer {
		t.Fatalf("expected guest viewer on public project, got role=%q err=%v", role, err)
	}
	if _, err := authz.EffectiveProjectRole(context.Background(), guest, priv.ID); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for guest on private project, got %v", err)
	}
	if _, err := authz.EffectiveProjectRole(context.Background(), outsider, priv.ID); !errors.Is(err, shared.ErrAccessDeniedRequestable) {
		t.Fatalf("expected ErrAccessDeniedRequestable for authenticated outsider on private project, got %v", err)
	}
	if _, err := authz.EffectiveNodeRole(context.Background(), outsider, 10); !errors.Is(err, shared.ErrAccessDeniedRequestable) {
		t.Fatalf("expected ErrAccessDeniedRequestable for authenticated outsider on private node, got %v", err)
	}
	if role, err := authz.EffectiveNodeRole(context.Background(), nodeUser, 10); err != nil || role != shared.RoleRedactor {
		t.Fatalf("expected node-specific redactor role, got role=%q err=%v", role, err)
	}
	if _, err := authz.RequireProjectRole(context.Background(), member, priv.ID, shared.RoleRedactor); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for comment member requiring redactor, got %v", err)
	}
	if role, err := authz.RequireProjectRole(context.Background(), owner, priv.ID, shared.RoleAdmin); err != nil || role != shared.RoleAdmin {
		t.Fatalf("expected owner to satisfy admin, got role=%q err=%v", role, err)
	}
	if role, err := authz.EffectiveNodeRole(context.Background(), guest, 11); err != nil || role != shared.RoleViewer {
		t.Fatalf("expected guest viewer on public node, got role=%q err=%v", role, err)
	}
	if err := authz.RequireSystemRole(guest, shared.SystemRoleAdmin); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest system role check, got %v", err)
	}
	if err := authz.RequireSystemRole(owner, shared.SystemRoleAdmin, shared.SystemRoleModerator); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden for regular user system role check, got %v", err)
	}
}

func TestSEC10RoleHierarchyInvariants(t *testing.T) {
	repo := newFakeWorkspaceRepo()
	for id, name := range map[int64]string{
		1: "owner",
		2: "admin1",
		3: "admin2",
		4: "redactor",
		5: "viewer",
	} {
		repo.users[id] = workspace.UserStatus{ID: id, Username: name}
	}

	proj, _ := repo.CreateProject(context.Background(), workspace.CreateProjectInput{
		Name:        "Core",
		OwnerID:     1,
		ProjectType: workspace.ProjectTypePrivate,
	})
	_, _ = repo.UpsertProjectMember(context.Background(), proj.ID, 2, shared.RoleAdmin)
	_, _ = repo.UpsertProjectMember(context.Background(), proj.ID, 3, shared.RoleAdmin)
	_, _ = repo.UpsertProjectMember(context.Background(), proj.ID, 4, shared.RoleRedactor)
	_, _ = repo.UpsertProjectMember(context.Background(), proj.ID, 5, shared.RoleViewer)
	repo.nodes[100] = workspace.NodeSummary{ID: 100, ProjectID: proj.ID, Name: "spec.pdf"}

	authz := NewAuthorizationService(repo)
	svc := NewService(repo, authz, &fakeActivityRecorder{})

	owner := shared.Actor{UserID: 1, Authenticated: true}
	admin1 := shared.Actor{UserID: 2, Authenticated: true}
	redactor := shared.Actor{UserID: 4, Authenticated: true}
	viewer := shared.Actor{UserID: 5, Authenticated: true}

	if _, err := svc.UpdateProjectMemberRole(context.Background(), admin1, proj.ID, 1, shared.RoleViewer); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("SEC-10 violated: admin modified owner, got %v", err)
	}
	if _, err := svc.UpdateProjectMemberRole(context.Background(), admin1, proj.ID, 3, shared.RoleRedactor); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("SEC-10 violated: admin demoted another admin, got %v", err)
	}
	if _, err := svc.UpdateProjectMemberRole(context.Background(), admin1, proj.ID, 4, shared.RoleAdmin); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("SEC-10 violated: admin promoted redactor to admin, got %v", err)
	}
	if err := svc.RemoveProjectMember(context.Background(), admin1, proj.ID, 3); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("SEC-10 violated: admin removed another admin, got %v", err)
	}
	if err := svc.RemoveProjectMember(context.Background(), admin1, proj.ID, 1); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("SEC-10 violated: admin removed owner, got %v", err)
	}

	if _, err := svc.ListProjectMembers(context.Background(), viewer, proj.ID); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected viewer forbidden from listing members, got %v", err)
	}
	updated, err := svc.UpdateProjectMemberRole(context.Background(), admin1, proj.ID, 5, shared.RoleComment)
	if err != nil || updated.RoleType != shared.RoleComment {
		t.Fatalf("expected admin to update viewer to comment, got role=%q err=%v", updated.RoleType, err)
	}
	if _, err := svc.ListProjectMembers(context.Background(), viewer, proj.ID); err != nil {
		t.Fatalf("expected promoted comment member allowed to list members, got %v", err)
	}
	updatedAdmin, err := svc.UpdateProjectMemberRole(context.Background(), owner, proj.ID, 3, shared.RoleRedactor)
	if err != nil || updatedAdmin.RoleType != shared.RoleRedactor {
		t.Fatalf("expected owner to demote admin, got role=%q err=%v", updatedAdmin.RoleType, err)
	}
	if _, err := svc.ListProjectMembers(context.Background(), redactor, proj.ID); err != nil {
		t.Fatalf("expected redactor allowed to list members, got %v", err)
	}

	pubType := workspace.ProjectTypePublic
	if _, err := svc.UpdateProject(context.Background(), admin1, proj.ID, UpdateProjectCommand{ProjectType: &pubType}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected non-owner forbidden from toggling visibility, got %v", err)
	}
	if err := svc.DeleteProject(context.Background(), admin1, proj.ID); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected non-owner forbidden from deleting project, got %v", err)
	}
	if _, err := svc.UpdateProject(context.Background(), owner, proj.ID, UpdateProjectCommand{ProjectType: &pubType}); err != nil {
		t.Fatalf("expected owner allowed to toggle visibility, got %v", err)
	}

	if _, err := svc.UpsertNodeRole(context.Background(), owner, 100, 5, shared.RoleAdmin); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error granting admin on node, got %v", err)
	}
	if _, err := svc.UpsertNodeRole(context.Background(), admin1, 100, 1, shared.RoleViewer); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected forbidden setting node role on owner, got %v", err)
	}
	if _, err := svc.UpsertNodeRole(context.Background(), admin1, 100, 5, shared.RoleRedactor); err != nil {
		t.Fatalf("expected admin allowed to grant node role to viewer, got %v", err)
	}
}

func TestListProjectsScopesForGuestAndUser(t *testing.T) {
	repo := newFakeWorkspaceRepo()
	repo.users[1] = workspace.UserStatus{ID: 1, Username: "alice"}
	_, _ = repo.CreateProject(context.Background(), workspace.CreateProjectInput{
		Name:        "PublicRepo",
		OwnerID:     1,
		ProjectType: workspace.ProjectTypePublic,
	})
	_, _ = repo.CreateProject(context.Background(), workspace.CreateProjectInput{
		Name:        "SecretRepo",
		OwnerID:     1,
		ProjectType: workspace.ProjectTypePrivate,
	})

	svc := NewService(repo, NewAuthorizationService(repo), nil)
	guest := shared.Actor{}

	pubList, err := svc.ListProjects(context.Background(), guest, ProjectScopePublic, shared.Page{})
	if err != nil || len(pubList) != 1 || pubList[0].Name != "PublicRepo" {
		t.Fatalf("expected 1 public project for guest, got %+v err=%v", pubList, err)
	}
	if _, err := svc.ListProjects(context.Background(), guest, ProjectScopeOwned, shared.Page{}); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected ErrUnauthorized for guest owned scope, got %v", err)
	}
}
