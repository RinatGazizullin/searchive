package storage

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
	domain "github.com/RinatGazizullin/searchive/backend/internal/domain/storage"
)

type fakeTxManager struct {
	calls atomic.Int32
}

func (f *fakeTxManager) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	f.calls.Add(1)
	return fn(ctx)
}

type fakeAccess struct {
	mu           sync.RWMutex
	projectRoles map[string]shared.Role
	nodeRoles    map[string]shared.Role
}

func newFakeAccess() *fakeAccess {
	return &fakeAccess{
		projectRoles: make(map[string]shared.Role),
		nodeRoles:    make(map[string]shared.Role),
	}
}

func (a *fakeAccess) grantProject(userID, projectID int64, role shared.Role) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.projectRoles[fmt.Sprintf("%d:%d", userID, projectID)] = role
}

func (a *fakeAccess) grantNode(userID, nodeID int64, role shared.Role) {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.nodeRoles[fmt.Sprintf("%d:%d", userID, nodeID)] = role
}

func (a *fakeAccess) EffectiveProjectRole(_ context.Context, actor shared.Actor, projectID int64) (shared.Role, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if r, ok := a.projectRoles[fmt.Sprintf("%d:%d", actor.UserID, projectID)]; ok {
		return r, nil
	}
	return "", shared.ErrForbidden
}

func (a *fakeAccess) EffectiveNodeRole(_ context.Context, actor shared.Actor, nodeID int64) (shared.Role, error) {
	a.mu.RLock()
	defer a.mu.RUnlock()
	if r, ok := a.nodeRoles[fmt.Sprintf("%d:%d", actor.UserID, nodeID)]; ok {
		return r, nil
	}
	return "", shared.ErrForbidden
}

func (a *fakeAccess) RequireProjectRole(ctx context.Context, actor shared.Actor, projectID int64, minRole shared.Role) (shared.Role, error) {
	role, err := a.EffectiveProjectRole(ctx, actor, projectID)
	if err != nil {
		return "", err
	}
	if !role.AtLeast(minRole) {
		return "", shared.ErrForbidden
	}
	return role, nil
}

func (a *fakeAccess) RequireNodeRole(ctx context.Context, actor shared.Actor, nodeID int64, minRole shared.Role) (shared.Role, error) {
	role, err := a.EffectiveNodeRole(ctx, actor, nodeID)
	if err != nil {
		return "", err
	}
	if !role.AtLeast(minRole) {
		return "", shared.ErrForbidden
	}
	return role, nil
}

func (a *fakeAccess) RequireSystemRole(actor shared.Actor, allowed ...shared.SystemRole) error {
	for _, r := range allowed {
		if actor.SystemRole == r {
			return nil
		}
	}
	return shared.ErrForbidden
}

type fakeSigner struct {
	mu       sync.Mutex
	failNext error
	now      func() time.Time
}

func (s *fakeSigner) PresignUpload(_ context.Context, objectKey string, contentLength int64, ttl time.Duration) (application.PresignedURL, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failNext != nil {
		err := s.failNext
		s.failNext = nil
		return application.PresignedURL{}, err
	}
	return application.PresignedURL{
		URL:       fmt.Sprintf("https://storage.local/put/%s?len=%d", objectKey, contentLength),
		ExpiresAt: s.now().Add(ttl),
	}, nil
}

func (s *fakeSigner) PresignDownload(_ context.Context, objectKey string, ttl time.Duration) (application.PresignedURL, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.failNext != nil {
		err := s.failNext
		s.failNext = nil
		return application.PresignedURL{}, err
	}
	return application.PresignedURL{
		URL:       fmt.Sprintf("https://storage.local/get/%s", objectKey),
		ExpiresAt: s.now().Add(ttl),
	}, nil
}

func (s *fakeSigner) PresignDelete(_ context.Context, objectKey string, ttl time.Duration) (application.PresignedURL, error) {
	return application.PresignedURL{
		URL:       fmt.Sprintf("https://storage.local/del/%s", objectKey),
		ExpiresAt: s.now().Add(ttl),
	}, nil
}

type fakeQuotaReader struct {
	mu        sync.RWMutex
	summaries map[int64]application.QuotaSummary
}

func (q *fakeQuotaReader) GetUserQuotaSummary(_ context.Context, userID int64) (application.QuotaSummary, error) {
	q.mu.RLock()
	defer q.mu.RUnlock()
	return q.summaries[userID], nil
}

func (q *fakeQuotaReader) LockUserForQuota(_ context.Context, _ int64) error {
	return nil
}

type fakeActivityRecorder struct {
	mu     sync.Mutex
	events []application.ActivityEvent
}

func (a *fakeActivityRecorder) Record(_ context.Context, event application.ActivityEvent) error {
	a.mu.Lock()
	defer a.mu.Unlock()
	a.events = append(a.events, event)
	return nil
}

type fakeJobNotifier struct {
	count atomic.Int32
}

func (j *fakeJobNotifier) Notify() {
	j.count.Add(1)
}

func (j *fakeJobNotifier) Subscribe() (<-chan struct{}, func()) {
	ch := make(chan struct{})
	return ch, func() {}
}

type fakeRepo struct {
	mu                   sync.Mutex
	now                  func() time.Time
	nextID               int64
	projects             map[int64]domain.ProjectInfo
	nodes                map[int64]domain.FileNode
	tags                 map[int64][]domain.UserTag
	locks                map[int64]domain.FileLock
	tickets              map[int64]domain.UploadTicket
	blobs                map[int64]domain.Blob
	snapshots            map[int64]domain.Snapshot
	contents             map[int64]domain.FileContent
	jobStatuses          map[int64]domain.JobStatus
	usernames            map[int64]string
	rebuiltVectorFileIDs []int64
	quotaLimitByOwner    map[int64]int64
}

func newFakeRepo(nowFn func() time.Time) *fakeRepo {
	return &fakeRepo{
		now:               nowFn,
		nextID:            100,
		projects:          make(map[int64]domain.ProjectInfo),
		nodes:             make(map[int64]domain.FileNode),
		tags:              make(map[int64][]domain.UserTag),
		locks:             make(map[int64]domain.FileLock),
		tickets:           make(map[int64]domain.UploadTicket),
		blobs:             make(map[int64]domain.Blob),
		snapshots:         make(map[int64]domain.Snapshot),
		contents:          make(map[int64]domain.FileContent),
		jobStatuses:       make(map[int64]domain.JobStatus),
		usernames:         map[int64]string{1: "owner", 2: "editor", 3: "bob"},
		quotaLimitByOwner: make(map[int64]int64),
	}
}

func (r *fakeRepo) allocID() int64 {
	r.nextID++
	return r.nextID
}

func (r *fakeRepo) GetProjectInfo(_ context.Context, projectID int64) (domain.ProjectInfo, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	p, ok := r.projects[projectID]
	if !ok {
		return domain.ProjectInfo{}, shared.ErrNotFound
	}
	return p, nil
}

func (r *fakeRepo) CreateNode(_ context.Context, params domain.CreateNodeParams) (domain.FileNode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.nodes {
		if existing.ProjectID == params.ProjectID && existing.TrashedAt == nil && existing.Name == params.Name && sameInt64Ptr(existing.ParentID, params.ParentID) {
			return domain.FileNode{}, shared.ErrConflict
		}
	}
	n := domain.FileNode{
		ID:        r.allocID(),
		ProjectID: params.ProjectID,
		Name:      params.Name,
		NodeType:  params.NodeType,
		FileKind:  params.FileKind,
		MimeType:  params.MimeType,
		CreatedBy: params.CreatedBy,
		CreatedAt: r.now(),
		UpdatedAt: r.now(),
		ParentID:  params.ParentID,
	}
	r.nodes[n.ID] = n
	return n, nil
}

func (r *fakeRepo) GetNodeByID(_ context.Context, id int64) (domain.FileNode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.nodes[id]
	if !ok {
		return domain.FileNode{}, shared.ErrNotFound
	}
	return n, nil
}

func (r *fakeRepo) ListFolderChildren(_ context.Context, projectID int64, parentID *int64) ([]domain.FileNode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]domain.FileNode, 0)
	for _, n := range r.nodes {
		if n.ProjectID == projectID && n.TrashedAt == nil && sameInt64Ptr(n.ParentID, parentID) {
			out = append(out, n)
		}
	}
	return out, nil
}

func (r *fakeRepo) GetFilePath(_ context.Context, nodeID int64) (string, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	parts := make([]string, 0)
	currID := nodeID
	for i := 0; i < 100; i++ {
		n, ok := r.nodes[currID]
		if !ok {
			break
		}
		parts = append([]string{n.Name}, parts...)
		if n.ParentID == nil {
			break
		}
		currID = *n.ParentID
	}
	return "/" + strings.Join(parts, "/"), nil
}

func (r *fakeRepo) HasTrashedAncestor(_ context.Context, nodeID int64) (bool, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.nodes[nodeID]
	if !ok {
		return false, nil
	}
	parent := n.ParentID
	for i := 0; i < 100 && parent != nil; i++ {
		p, ok := r.nodes[*parent]
		if !ok {
			return false, nil
		}
		if p.TrashedAt != nil {
			return true, nil
		}
		parent = p.ParentID
	}
	return false, nil
}

func (r *fakeRepo) RenameNode(_ context.Context, id int64, name string) (domain.FileNode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.nodes[id]
	if !ok || n.TrashedAt != nil {
		return domain.FileNode{}, shared.ErrNotFound
	}
	n.Name = name
	n.UpdatedAt = r.now()
	r.nodes[id] = n
	return n, nil
}

func (r *fakeRepo) MoveNode(_ context.Context, id int64, parentID *int64) (domain.FileNode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.nodes[id]
	if !ok || n.TrashedAt != nil {
		return domain.FileNode{}, shared.ErrNotFound
	}
	n.ParentID = parentID
	n.UpdatedAt = r.now()
	r.nodes[id] = n
	return n, nil
}

func (r *fakeRepo) TrashNode(_ context.Context, id int64) (domain.FileNode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.nodes[id]
	if !ok || n.TrashedAt != nil {
		return domain.FileNode{}, shared.ErrNotFound
	}
	ts := r.now()
	n.TrashedAt = &ts
	n.UpdatedAt = ts
	r.nodes[id] = n
	return n, nil
}

func (r *fakeRepo) ListTrashedNodes(_ context.Context, projectID int64, _ shared.Page) ([]domain.FileNode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]domain.FileNode, 0)
	for _, n := range r.nodes {
		if n.ProjectID == projectID && n.TrashedAt != nil {
			out = append(out, n)
		}
	}
	return out, nil
}

func (r *fakeRepo) RestoreNode(_ context.Context, id int64) (domain.FileNode, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	n, ok := r.nodes[id]
	if !ok || n.TrashedAt == nil {
		return domain.FileNode{}, shared.ErrNotFound
	}
	n.TrashedAt = nil
	n.UpdatedAt = r.now()
	r.nodes[id] = n
	return n, nil
}

func (r *fakeRepo) DeleteNode(_ context.Context, id int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	delete(r.nodes, id)
	return nil
}

func (r *fakeRepo) ListNodeUserTags(_ context.Context, nodeID int64) ([]domain.UserTag, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	return append([]domain.UserTag(nil), r.tags[nodeID]...), nil
}

func (r *fakeRepo) AddUserTag(_ context.Context, nodeID int64, tag string, createdBy *int64) (domain.UserTag, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	for _, existing := range r.tags[nodeID] {
		if existing.Tag == tag {
			return existing, nil
		}
	}
	ut := domain.UserTag{NodeID: nodeID, Tag: tag, CreatedBy: createdBy, CreatedAt: r.now()}
	r.tags[nodeID] = append(r.tags[nodeID], ut)
	return ut, nil
}

func (r *fakeRepo) RemoveUserTag(_ context.Context, nodeID int64, tag string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	filtered := make([]domain.UserTag, 0, len(r.tags[nodeID]))
	for _, existing := range r.tags[nodeID] {
		if existing.Tag != tag {
			filtered = append(filtered, existing)
		}
	}
	r.tags[nodeID] = filtered
	return nil
}

func (r *fakeRepo) RebuildLatestSnapshotSearchVector(_ context.Context, fileID int64) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	r.rebuiltVectorFileIDs = append(r.rebuiltVectorFileIDs, fileID)
	return nil
}

func (r *fakeRepo) AcquireFileLock(_ context.Context, fileID, userID int64, ttl time.Duration) (int64, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	if existing, ok := r.locks[fileID]; ok && existing.IsActiveAt(r.now()) {
		if existing.LockedBy != userID {
			return 0, shared.ErrFileLocked
		}
		existing.ExpiresAt = r.now().Add(ttl)
		r.locks[fileID] = existing
		return existing.ID, nil
	}
	lock := domain.FileLock{
		ID:               r.allocID(),
		FileID:           fileID,
		LockedBy:         userID,
		LockedByUsername: r.usernames[userID],
		Status:           domain.LockStatusActive,
		CreatedAt:        r.now(),
		ExpiresAt:        r.now().Add(ttl),
	}
	r.locks[fileID] = lock
	return lock.ID, nil
}

func (r *fakeRepo) GetActiveFileLock(_ context.Context, fileID int64) (domain.FileLock, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lock, ok := r.locks[fileID]
	if !ok || !lock.IsActiveAt(r.now()) {
		return domain.FileLock{}, shared.ErrNotFound
	}
	return lock, nil
}

func (r *fakeRepo) ReleaseFileLockByHolder(_ context.Context, fileID, userID int64) (domain.FileLock, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lock, ok := r.locks[fileID]
	if !ok || lock.Status != domain.LockStatusActive || lock.LockedBy != userID {
		return domain.FileLock{}, shared.ErrNotFound
	}
	lock.Status = domain.LockStatusReleased
	r.locks[fileID] = lock
	return lock, nil
}

func (r *fakeRepo) ForceReleaseFileLock(_ context.Context, fileID int64) (domain.FileLock, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	lock, ok := r.locks[fileID]
	if !ok || lock.Status != domain.LockStatusActive {
		return domain.FileLock{}, shared.ErrNotFound
	}
	lock.Status = domain.LockStatusReleased
	r.locks[fileID] = lock
	return lock, nil
}

func (r *fakeRepo) CreateUploadTicket(_ context.Context, params domain.CreateUploadTicketParams) (domain.UploadTicket, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	proj := r.projects[params.ProjectID]
	if limit, ok := r.quotaLimitByOwner[proj.OwnerID]; ok && params.Size > limit {
		return domain.UploadTicket{}, shared.ErrQuotaExceeded
	}
	t := domain.UploadTicket{
		ID:           r.allocID(),
		ProjectID:    params.ProjectID,
		ParentID:     params.ParentID,
		TargetFileID: params.TargetFileID,
		UserID:       params.UserID,
		CreatedAt:    r.now(),
		ExpiresAt:    params.ExpiresAt,
		Status:       domain.UploadStatusPending,
		ObjectKey:    params.ObjectKey,
		Size:         params.Size,
		FileName:     params.FileName,
	}
	r.tickets[t.ID] = t
	return t, nil
}

func (r *fakeRepo) GetUploadTicketByID(_ context.Context, id int64) (domain.UploadTicket, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tickets[id]
	if !ok {
		return domain.UploadTicket{}, shared.ErrNotFound
	}
	return t, nil
}

func (r *fakeRepo) CompleteUploadTicket(_ context.Context, id int64, targetFileID *int64) (domain.UploadTicket, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tickets[id]
	if !ok || !t.CanCompleteAt(r.now()) {
		return domain.UploadTicket{}, shared.ErrNotFound
	}
	now := r.now()
	t.Status = domain.UploadStatusCompleted
	if targetFileID != nil {
		t.TargetFileID = targetFileID
	}
	t.CompletedAt = &now
	r.tickets[id] = t
	return t, nil
}

func (r *fakeRepo) FailUploadTicket(_ context.Context, id int64) (domain.UploadTicket, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	t, ok := r.tickets[id]
	if !ok || (t.Status != domain.UploadStatusPending && t.Status != domain.UploadStatusUploaded) {
		return domain.UploadTicket{}, shared.ErrNotFound
	}
	t.Status = domain.UploadStatusFailed
	r.tickets[id] = t
	return t, nil
}

func (r *fakeRepo) CreateBlob(_ context.Context, params domain.CreateBlobParams) (domain.Blob, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	b := domain.Blob{
		ID:        r.allocID(),
		OwnerID:   params.OwnerID,
		ObjectKey: params.ObjectKey,
		Size:      params.Size,
		Hash:      params.Hash,
		RefCount:  0,
		CreatedAt: r.now(),
	}
	r.blobs[b.ID] = b
	return b, nil
}

func (r *fakeRepo) CreateSnapshot(_ context.Context, params domain.CreateSnapshotParams) (domain.Snapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var maxVer int32
	for _, s := range r.snapshots {
		if s.FileID == params.FileID && s.Version > maxVer {
			maxVer = s.Version
		}
	}
	ver := maxVer + 1
	if params.Version != nil {
		ver = *params.Version
	}
	blob := r.blobs[params.BlobID]
	blob.RefCount++
	r.blobs[params.BlobID] = blob

	s := domain.Snapshot{
		ID:                r.allocID(),
		FileID:            params.FileID,
		BlobID:            params.BlobID,
		Version:           ver,
		Size:              blob.Size,
		Hash:              blob.Hash,
		PreviewObjectKey:  params.PreviewObjectKey,
		FullTextObjectKey: params.FullTextObjectKey,
		BlobObjectKey:     blob.ObjectKey,
		ModifiedAt:        r.now(),
		ModifiedBy:        params.ModifiedBy,
	}
	if params.ModifiedBy != nil {
		u := r.usernames[*params.ModifiedBy]
		s.ModifiedByUsername = &u
	}
	r.snapshots[s.ID] = s
	return s, nil
}

func (r *fakeRepo) GetLatestSnapshotByFileID(_ context.Context, fileID int64) (domain.Snapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	var latest domain.Snapshot
	found := false
	for _, s := range r.snapshots {
		if s.FileID == fileID && (!found || s.Version > latest.Version) {
			latest = s
			found = true
		}
	}
	if !found {
		return domain.Snapshot{}, shared.ErrNotFound
	}
	return latest, nil
}

func (r *fakeRepo) GetSnapshotByID(_ context.Context, id int64) (domain.Snapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	s, ok := r.snapshots[id]
	if !ok {
		return domain.Snapshot{}, shared.ErrNotFound
	}
	return s, nil
}

func (r *fakeRepo) ListFileSnapshots(_ context.Context, fileID int64) ([]domain.Snapshot, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]domain.Snapshot, 0)
	for _, s := range r.snapshots {
		if s.FileID == fileID {
			out = append(out, s)
		}
	}
	for i := 0; i < len(out); i++ {
		for j := i + 1; j < len(out); j++ {
			if out[j].Version > out[i].Version {
				out[i], out[j] = out[j], out[i]
			}
		}
	}
	return out, nil
}

func (r *fakeRepo) GetFileContentBySnapshotID(_ context.Context, snapshotID int64) (domain.FileContent, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	c, ok := r.contents[snapshotID]
	if !ok {
		return domain.FileContent{}, shared.ErrNotFound
	}
	return c, nil
}

func (r *fakeRepo) GetLatestProcessingJobStatus(_ context.Context, snapshotID int64) (domain.JobStatus, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	st, ok := r.jobStatuses[snapshotID]
	if !ok {
		return "", shared.ErrNotFound
	}
	return st, nil
}

func sameInt64Ptr(a, b *int64) bool {
	if a == nil && b == nil {
		return true
	}
	if a == nil || b == nil {
		return false
	}
	return *a == *b
}

type testEnv struct {
	svc      *Service
	repo     *fakeRepo
	access   *fakeAccess
	tx       *fakeTxManager
	signer   *fakeSigner
	quota    *fakeQuotaReader
	activity *fakeActivityRecorder
	notifier *fakeJobNotifier
	now      time.Time
}

func newTestEnv() *testEnv {
	env := &testEnv{
		now:      time.Date(2026, 12, 21, 12, 0, 0, 0, time.UTC),
		access:   newFakeAccess(),
		tx:       &fakeTxManager{},
		quota:    &fakeQuotaReader{summaries: make(map[int64]application.QuotaSummary)},
		activity: &fakeActivityRecorder{},
		notifier: &fakeJobNotifier{},
	}
	nowFn := func() time.Time { return env.now }
	env.repo = newFakeRepo(nowFn)
	env.signer = &fakeSigner{now: nowFn}
	env.repo.projects[1] = domain.ProjectInfo{ID: 1, OwnerID: 1, Name: "Alpha"}
	env.access.grantProject(1, 1, shared.RoleAdmin)
	env.access.grantProject(2, 1, shared.RoleRedactor)
	env.access.grantProject(3, 1, shared.RoleViewer)

	env.svc = NewService(Dependencies{
		Repo:        env.repo,
		TxManager:   env.tx,
		Access:      env.access,
		Signer:      env.signer,
		QuotaReader: env.quota,
		Activity:    env.activity,
		JobNotifier: env.notifier,
		Now:         nowFn,
	})
	return env
}

func actorOf(id int64, username string) shared.Actor {
	return shared.Actor{UserID: id, Username: username, Authenticated: true, SystemRole: shared.SystemRoleUser}
}

func TestFolderTreeMoveTrashRestoreAndTags(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	owner := actorOf(1, "owner")
	editor := actorOf(2, "editor")
	guest := shared.Actor{}

	rootFolder, err := env.svc.CreateFolder(ctx, owner, CreateFolderInput{ProjectID: 1, Name: "Docs"})
	if err != nil {
		t.Fatalf("CreateFolder failed: %v", err)
	}
	env.access.grantNode(1, rootFolder.ID, shared.RoleAdmin)
	env.access.grantNode(2, rootFolder.ID, shared.RoleRedactor)
	env.access.grantNode(0, rootFolder.ID, shared.RoleViewer)

	childFolder, err := env.svc.CreateFolder(ctx, editor, CreateFolderInput{ProjectID: 1, ParentID: &rootFolder.ID, Name: "2026"})
	if err != nil {
		t.Fatalf("nested CreateFolder failed: %v", err)
	}
	env.access.grantNode(1, childFolder.ID, shared.RoleAdmin)
	env.access.grantNode(2, childFolder.ID, shared.RoleRedactor)

	children, err := env.svc.ListFolderChildren(ctx, guest, 1, &rootFolder.ID)
	if err != nil || len(children) != 1 || children[0].ID != childFolder.ID {
		t.Fatalf("guest ListFolderChildren failed: children=%+v err=%v", children, err)
	}

	if _, err := env.svc.MoveNode(ctx, owner, rootFolder.ID, &childFolder.ID); !errors.Is(err, shared.ErrHierarchyCycle) {
		t.Fatalf("expected ErrHierarchyCycle moving parent into child, got %v", err)
	}

	newName := "Reports"
	updated, err := env.svc.UpdateNode(ctx, editor, UpdateNodeInput{
		NodeID:     childFolder.ID,
		Name:       &newName,
		MoveParent: true,
		ParentID:   nil,
	})
	if err != nil {
		t.Fatalf("UpdateNode failed: %v", err)
	}
	if updated.Name != "Reports" || updated.ParentID != nil {
		t.Fatalf("unexpected updated folder: %+v", updated)
	}

	_, err = env.svc.MoveNode(ctx, owner, childFolder.ID, &rootFolder.ID)
	if err != nil {
		t.Fatalf("MoveNode back failed: %v", err)
	}

	if _, err := env.svc.TrashNode(ctx, owner, rootFolder.ID); err != nil {
		t.Fatalf("TrashNode failed: %v", err)
	}

	if _, err := env.svc.RenameNode(ctx, owner, childFolder.ID, "ShouldFail"); !errors.Is(err, shared.ErrFileTrashed) {
		t.Fatalf("expected ErrFileTrashed for child with trashed ancestor, got %v", err)
	}
	if err := env.svc.DeleteNodePermanently(ctx, owner, childFolder.ID); !errors.Is(err, shared.ErrFileTrashed) {
		t.Fatalf("expected ErrFileTrashed deleting child with trashed ancestor, got %v", err)
	}

	trashedList, err := env.svc.ListTrash(ctx, editor, 1, shared.Page{})
	if err != nil || len(trashedList) != 1 {
		t.Fatalf("ListTrash unexpected result: %+v err=%v", trashedList, err)
	}

	if _, err := env.svc.RestoreNode(ctx, owner, rootFolder.ID); err != nil {
		t.Fatalf("RestoreNode failed: %v", err)
	}

	kind := domain.FileKindDocument
	fileNode, err := env.repo.CreateNode(ctx, domain.CreateNodeParams{
		ProjectID: 1,
		Name:      "spec.pdf",
		NodeType:  domain.NodeTypeFile,
		FileKind:  &kind,
		ParentID:  &rootFolder.ID,
	})
	if err != nil {
		t.Fatalf("CreateNode file failed: %v", err)
	}
	env.access.grantNode(1, fileNode.ID, shared.RoleAdmin)
	env.access.grantNode(2, fileNode.ID, shared.RoleRedactor)

	tag, err := env.svc.AddUserTag(ctx, editor, fileNode.ID, "  urgent  ")
	if err != nil || tag.Tag != "urgent" {
		t.Fatalf("AddUserTag failed: %+v err=%v", tag, err)
	}
	if len(env.repo.rebuiltVectorFileIDs) != 1 || env.repo.rebuiltVectorFileIDs[0] != fileNode.ID {
		t.Fatalf("expected RebuildLatestSnapshotSearchVector on AddUserTag, got %v", env.repo.rebuiltVectorFileIDs)
	}

	if err := env.svc.RemoveUserTag(ctx, editor, fileNode.ID, "urgent"); err != nil {
		t.Fatalf("RemoveUserTag failed: %v", err)
	}
	if len(env.repo.rebuiltVectorFileIDs) != 2 {
		t.Fatalf("expected RebuildLatestSnapshotSearchVector on RemoveUserTag, got %v", env.repo.rebuiltVectorFileIDs)
	}
}

func TestLocksLifecycleAndForceRelease(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	owner := actorOf(1, "owner")
	editor := actorOf(2, "editor")
	bob := actorOf(3, "bob")

	kind := domain.FileKindDocument
	file, err := env.repo.CreateNode(ctx, domain.CreateNodeParams{
		ProjectID: 1,
		Name:      "contract.docx",
		NodeType:  domain.NodeTypeFile,
		FileKind:  &kind,
	})
	if err != nil {
		t.Fatalf("create file: %v", err)
	}
	env.access.grantNode(1, file.ID, shared.RoleAdmin)
	env.access.grantNode(2, file.ID, shared.RoleRedactor)
	env.access.grantNode(3, file.ID, shared.RoleRedactor)

	lock, err := env.svc.AcquireLock(ctx, editor, file.ID, 0)
	if err != nil {
		t.Fatalf("AcquireLock failed: %v", err)
	}
	if !lock.ExpiresAt.Equal(env.now.Add(domain.DefaultLockTTL)) {
		t.Fatalf("expected 2h default TTL, got %v", lock.ExpiresAt.Sub(env.now))
	}

	_, err = env.svc.AcquireLock(ctx, bob, file.ID, time.Hour)
	var lockErr *shared.FileLockedError
	if !errors.As(err, &lockErr) {
		t.Fatalf("expected FileLockedError, got %v", err)
	}
	if lockErr.LockedBy != 2 || lockErr.LockedByUsername != "editor" {
		t.Fatalf("unexpected lock error payload: %+v", lockErr)
	}

	if err := env.svc.ReleaseLock(ctx, bob, file.ID); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden when non-holder releases lock, got %v", err)
	}

	if err := env.svc.ForceReleaseLock(ctx, bob, file.ID); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden when non-admin force releases lock, got %v", err)
	}

	if err := env.svc.ForceReleaseLock(ctx, owner, file.ID); err != nil {
		t.Fatalf("ForceReleaseLock by owner failed: %v", err)
	}
	if len(env.activity.events) != 1 {
		t.Fatalf("expected 1 notification event on ForceReleaseLock, got %d", len(env.activity.events))
	}
	ev := env.activity.events[0]
	if ev.Action != "lock.force_released" || len(ev.TargetUserIDs) != 1 || ev.TargetUserIDs[0] != 2 {
		t.Fatalf("unexpected activity event: %+v", ev)
	}
}

func TestThreeStepUploadQuotaLockAutoReleaseAndVersions(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	owner := actorOf(1, "owner")
	editor := actorOf(2, "editor")
	bob := actorOf(3, "bob")

	env.repo.quotaLimitByOwner[1] = 10000
	env.quota.summaries[1] = application.QuotaSummary{
		TotalCapacity:  10000,
		UsedBytes:      9000,
		AvailableBytes: 1000,
	}

	_, err := env.svc.InitUpload(ctx, editor, InitUploadInput{
		ProjectID: 1,
		FileName:  "huge.pdf",
		Size:      20000,
	})
	var quotaErr *shared.QuotaExceededError
	if !errors.As(err, &quotaErr) {
		t.Fatalf("expected QuotaExceededError, got %v", err)
	}
	if quotaErr.OwnerID != 1 || quotaErr.Requested != 20000 || quotaErr.Available != 1000 {
		t.Fatalf("unexpected QuotaExceededError: %+v", quotaErr)
	}
	if len(env.activity.events) != 1 || env.activity.events[0].Action != "quota.exceeded" || env.activity.events[0].TargetUserIDs[0] != 1 {
		t.Fatalf("expected quota.exceeded notification to owner, got %+v", env.activity.events)
	}

	var detailsMap map[string]any
	if err := json.Unmarshal(env.activity.events[0].Details, &detailsMap); err != nil {
		t.Fatalf("expected valid JSON details: %v", err)
	}

	initRes, err := env.svc.InitUpload(ctx, editor, InitUploadInput{
		ProjectID: 1,
		FileName:  "design.png",
		Size:      2048,
	})
	if err != nil {
		t.Fatalf("InitUpload failed: %v", err)
	}
	if !strings.HasPrefix(initRes.ObjectKey, "blobs/1/") || len(initRes.ObjectKey) < 40 {
		t.Fatalf("expected high-entropy object key, got %q", initRes.ObjectKey)
	}

	mime := "image/png"
	completeRes, err := env.svc.CompleteUpload(ctx, editor, CompleteUploadInput{
		TicketID: initRes.TicketID,
		MimeType: &mime,
	})
	if err != nil {
		t.Fatalf("CompleteUpload failed: %v", err)
	}
	fileID := completeRes.File.ID
	v1Snap := completeRes.Snapshot
	if v1Snap.Version != 1 || completeRes.File.FileKind == nil || *completeRes.File.FileKind != domain.FileKindImage {
		t.Fatalf("unexpected v1 result: file=%+v snap=%+v", completeRes.File, v1Snap)
	}
	if env.repo.blobs[v1Snap.BlobID].OwnerID != 1 {
		t.Fatalf("expected blob owner to be project owner 1, got %d", env.repo.blobs[v1Snap.BlobID].OwnerID)
	}
	if env.notifier.count.Load() != 1 {
		t.Fatalf("expected JobNotifier.Notify call, got %d", env.notifier.count.Load())
	}

	env.access.grantNode(1, fileID, shared.RoleAdmin)
	env.access.grantNode(2, fileID, shared.RoleRedactor)
	env.access.grantNode(3, fileID, shared.RoleRedactor)

	if _, err := env.svc.AcquireLock(ctx, editor, fileID, time.Hour); err != nil {
		t.Fatalf("AcquireLock by editor failed: %v", err)
	}

	_, err = env.svc.InitUpload(ctx, bob, InitUploadInput{
		ProjectID:    1,
		FileName:     "design.png",
		Size:         3000,
		TargetFileID: &fileID,
	})
	var lockErr *shared.FileLockedError
	if !errors.As(err, &lockErr) || lockErr.LockedBy != 2 {
		t.Fatalf("expected FileLockedError before upload when locked by editor, got %v", err)
	}

	initV2, err := env.svc.InitUpload(ctx, editor, InitUploadInput{
		ProjectID:    1,
		FileName:     "design.png",
		Size:         3000,
		TargetFileID: &fileID,
	})
	if err != nil {
		t.Fatalf("lock holder InitUpload v2 failed: %v", err)
	}

	completeV2, err := env.svc.CompleteUpload(ctx, editor, CompleteUploadInput{TicketID: initV2.TicketID})
	if err != nil {
		t.Fatalf("CompleteUpload v2 failed: %v", err)
	}
	if completeV2.Snapshot.Version != 2 {
		t.Fatalf("expected version 2, got %d", completeV2.Snapshot.Version)
	}
	if _, err := env.repo.GetActiveFileLock(ctx, fileID); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected lock to be auto-released after holder upload, got %v", err)
	}

	if _, err := env.svc.AcquireLock(ctx, owner, fileID, time.Hour); err != nil {
		t.Fatalf("AcquireLock by owner failed: %v", err)
	}
	if _, err := env.svc.RestoreVersion(ctx, editor, fileID, v1Snap.ID); !errors.As(err, &lockErr) {
		t.Fatalf("expected FileLockedError on RestoreVersion under foreign lock, got %v", err)
	}
	if err := env.svc.ReleaseLock(ctx, owner, fileID); err != nil {
		t.Fatalf("ReleaseLock by owner failed: %v", err)
	}

	blobsBeforeRestore := len(env.repo.blobs)
	v3Snap, err := env.svc.RestoreVersion(ctx, editor, fileID, v1Snap.ID)
	if err != nil {
		t.Fatalf("RestoreVersion failed: %v", err)
	}
	if v3Snap.Version != 3 || v3Snap.BlobID != v1Snap.BlobID {
		t.Fatalf("expected v3 reusing v1 blob %d, got %+v", v1Snap.BlobID, v3Snap)
	}
	if len(env.repo.blobs) != blobsBeforeRestore {
		t.Fatal("RestoreVersion must not create a new blob")
	}
	if env.notifier.count.Load() != 3 {
		t.Fatalf("expected 3 JobNotifier calls, got %d", env.notifier.count.Load())
	}

	versions, err := env.svc.ListVersions(ctx, bob, fileID)
	if err != nil || len(versions) != 3 || versions[0].Version != 3 {
		t.Fatalf("unexpected ListVersions: %+v err=%v", versions, err)
	}

	dl, err := env.svc.GetDownloadURL(ctx, bob, fileID, nil)
	if err != nil || !strings.Contains(dl.URL, v3Snap.BlobObjectKey) {
		t.Fatalf("GetDownloadURL failed: %+v err=%v", dl, err)
	}

	if _, err := env.svc.GetPreviewURL(ctx, bob, fileID, nil); !errors.Is(err, shared.ErrNotFound) {
		t.Fatalf("expected ErrNotFound when preview is absent, got %v", err)
	}

	previewKey := "previews/1/v3.jpg"
	s3 := env.repo.snapshots[v3Snap.ID]
	s3.PreviewObjectKey = &previewKey
	env.repo.snapshots[v3Snap.ID] = s3

	pv, err := env.svc.GetPreviewURL(ctx, bob, fileID, &v3Snap.ID)
	if err != nil || !strings.Contains(pv.URL, previewKey) {
		t.Fatalf("GetPreviewURL failed: %+v err=%v", pv, err)
	}

	env.repo.contents[v3Snap.ID] = domain.FileContent{
		SnapshotID: v3Snap.ID,
		AutoTags:   []string{"diagram"},
		CreatedAt:  env.now,
	}
	env.repo.jobStatuses[v3Snap.ID] = domain.JobStatusDone

	details, err := env.svc.GetNodeDetails(ctx, editor, fileID)
	if err != nil {
		t.Fatalf("GetNodeDetails failed: %v", err)
	}
	if details.LatestSnapshot == nil || details.LatestSnapshot.ID != v3Snap.ID {
		t.Fatalf("expected latest snapshot v3, got %+v", details.LatestSnapshot)
	}
	if details.Content == nil || len(details.Content.AutoTags) != 1 {
		t.Fatalf("expected file content in details, got %+v", details.Content)
	}
	if details.ProcessingStatus == nil || *details.ProcessingStatus != domain.JobStatusDone {
		t.Fatalf("expected done processing status, got %+v", details.ProcessingStatus)
	}
}

func TestInitUploadSignerFailureCancelsTicketAndCancelUpload(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	editor := actorOf(2, "editor")

	env.signer.failNext = shared.ErrStorageUnavailable
	_, err := env.svc.InitUpload(ctx, editor, InitUploadInput{
		ProjectID: 1,
		FileName:  "doc.pdf",
		Size:      1024,
	})
	if !errors.Is(err, shared.ErrStorageUnavailable) {
		t.Fatalf("expected ErrStorageUnavailable, got %v", err)
	}
	for _, tk := range env.repo.tickets {
		if tk.Status != domain.UploadStatusFailed {
			t.Fatalf("expected ticket to be failed on signer error, got %s", tk.Status)
		}
	}

	initRes, err := env.svc.InitUpload(ctx, editor, InitUploadInput{
		ProjectID: 1,
		FileName:  "cancelme.pdf",
		Size:      1024,
	})
	if err != nil {
		t.Fatalf("InitUpload failed: %v", err)
	}
	if err := env.svc.CancelUpload(ctx, actorOf(3, "bob"), initRes.TicketID); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected ErrForbidden cancelling another user's ticket, got %v", err)
	}
	if err := env.svc.CancelUpload(ctx, editor, initRes.TicketID); err != nil {
		t.Fatalf("CancelUpload failed: %v", err)
	}
	if err := env.svc.CancelUpload(ctx, editor, initRes.TicketID); !errors.Is(err, shared.ErrInvalidTransition) {
		t.Fatalf("expected ErrInvalidTransition on double cancel, got %v", err)
	}
}

func TestConcurrentUploadsAndLockRaces(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	editor := actorOf(2, "editor")
	bob := actorOf(3, "bob")

	kind := domain.FileKindDocument
	file, err := env.repo.CreateNode(ctx, domain.CreateNodeParams{
		ProjectID: 1,
		Name:      "shared.txt",
		NodeType:  domain.NodeTypeFile,
		FileKind:  &kind,
	})
	if err != nil {
		t.Fatalf("create file: %v", err)
	}
	env.access.grantNode(2, file.ID, shared.RoleRedactor)
	env.access.grantNode(3, file.ID, shared.RoleRedactor)

	var lockWins atomic.Int32
	var lockRejects atomic.Int32
	var wg sync.WaitGroup
	for _, act := range []shared.Actor{editor, bob} {
		wg.Add(1)
		go func(a shared.Actor) {
			defer wg.Done()
			_, lErr := env.svc.AcquireLock(ctx, a, file.ID, time.Hour)
			if lErr == nil {
				lockWins.Add(1)
			} else if errors.Is(lErr, shared.ErrFileLocked) {
				lockRejects.Add(1)
			}
		}(act)
	}
	wg.Wait()
	if lockWins.Load() != 1 || lockRejects.Load() != 1 {
		t.Fatalf("expected 1 lock win and 1 rejection, got wins=%d rejects=%d", lockWins.Load(), lockRejects.Load())
	}
	_ = env.svc.ForceReleaseLock(ctx, actorOf(1, "owner"), file.ID)

	const parallelUploads = 6
	versionSet := make(map[int32]bool)
	var versionMu sync.Mutex
	var uploadWg sync.WaitGroup
	for i := 0; i < parallelUploads; i++ {
		uploadWg.Add(1)
		go func() {
			defer uploadWg.Done()
			initRes, iErr := env.svc.InitUpload(ctx, editor, InitUploadInput{
				ProjectID:    1,
				FileName:     "shared.txt",
				Size:         512,
				TargetFileID: &file.ID,
			})
			if iErr != nil {
				t.Errorf("parallel InitUpload failed: %v", iErr)
				return
			}
			compRes, cErr := env.svc.CompleteUpload(ctx, editor, CompleteUploadInput{TicketID: initRes.TicketID})
			if cErr != nil {
				t.Errorf("parallel CompleteUpload failed: %v", cErr)
				return
			}
			versionMu.Lock()
			versionSet[compRes.Snapshot.Version] = true
			versionMu.Unlock()
		}()
	}
	uploadWg.Wait()
	if len(versionSet) != parallelUploads {
		t.Fatalf("expected %d distinct version numbers, got %d", parallelUploads, len(versionSet))
	}
}

func TestCompleteUploadRechecksForeignLockAndOwnerQuotaNoSelfNotify(t *testing.T) {
	env := newTestEnv()
	ctx := context.Background()
	owner := actorOf(1, "owner")
	editor := actorOf(2, "editor")
	bob := actorOf(3, "bob")

	env.repo.quotaLimitByOwner[1] = 1000
	_, err := env.svc.InitUpload(ctx, owner, InitUploadInput{
		ProjectID: 1,
		FileName:  "huge.bin",
		Size:      5000,
	})
	var quotaErr *shared.QuotaExceededError
	if !errors.As(err, &quotaErr) {
		t.Fatalf("expected QuotaExceededError for owner, got %v", err)
	}
	if len(env.activity.events) != 0 {
		t.Fatalf("owner should not receive self quota notification, got %+v", env.activity.events)
	}

	env.repo.quotaLimitByOwner[1] = 100000
	kind := domain.FileKindDocument
	file, err := env.repo.CreateNode(ctx, domain.CreateNodeParams{
		ProjectID: 1,
		Name:      "toctou.pdf",
		NodeType:  domain.NodeTypeFile,
		FileKind:  &kind,
	})
	if err != nil {
		t.Fatalf("create file: %v", err)
	}
	env.access.grantNode(2, file.ID, shared.RoleRedactor)
	env.access.grantNode(3, file.ID, shared.RoleRedactor)

	initRes, err := env.svc.InitUpload(ctx, editor, InitUploadInput{
		ProjectID:    1,
		FileName:     "toctou.pdf",
		Size:         512,
		TargetFileID: &file.ID,
	})
	if err != nil {
		t.Fatalf("InitUpload failed: %v", err)
	}

	if _, err := env.svc.AcquireLock(ctx, bob, file.ID, time.Hour); err != nil {
		t.Fatalf("AcquireLock by bob failed: %v", err)
	}

	_, err = env.svc.CompleteUpload(ctx, editor, CompleteUploadInput{TicketID: initRes.TicketID})
	var lockErr *shared.FileLockedError
	if !errors.As(err, &lockErr) || lockErr.LockedBy != 3 {
		t.Fatalf("expected FileLockedError on CompleteUpload when locked after InitUpload, got %v", err)
	}
}
