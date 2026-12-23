package moderation_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	appmod "github.com/RinatGazizullin/searchive/backend/internal/application/moderation"
	domainmod "github.com/RinatGazizullin/searchive/backend/internal/domain/moderation"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type fakeModTx struct {
	calls int
}

func (f *fakeModTx) WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error {
	f.calls++
	return fn(ctx)
}

type fakeModRecorder struct {
	events []application.ActivityEvent
}

func (f *fakeModRecorder) Record(_ context.Context, event application.ActivityEvent) error {
	f.events = append(f.events, event)
	return nil
}

type fakeModAccess struct {
	projectRole shared.Role
	projectErr  error
	nodeRole    shared.Role
	nodeErr     error
}

func (f *fakeModAccess) EffectiveProjectRole(_ context.Context, _ shared.Actor, _ int64) (shared.Role, error) {
	return f.projectRole, f.projectErr
}

func (f *fakeModAccess) EffectiveNodeRole(_ context.Context, _ shared.Actor, _ int64) (shared.Role, error) {
	if f.nodeRole != "" || f.nodeErr != nil {
		return f.nodeRole, f.nodeErr
	}
	return f.projectRole, f.projectErr
}

func (f *fakeModAccess) RequireProjectRole(_ context.Context, _ shared.Actor, _ int64, minRole shared.Role) (shared.Role, error) {
	if f.projectErr != nil {
		return "", f.projectErr
	}
	if !f.projectRole.AtLeast(minRole) {
		return "", shared.ErrForbidden
	}
	return f.projectRole, nil
}

func (f *fakeModAccess) RequireNodeRole(_ context.Context, _ shared.Actor, _ int64, minRole shared.Role) (shared.Role, error) {
	if f.nodeRole != "" || f.nodeErr != nil {
		if f.nodeErr != nil {
			return "", f.nodeErr
		}
		if !f.nodeRole.AtLeast(minRole) {
			return "", shared.ErrForbidden
		}
		return f.nodeRole, nil
	}
	if f.projectErr != nil {
		return "", f.projectErr
	}
	if !f.projectRole.AtLeast(minRole) {
		return "", shared.ErrForbidden
	}
	return f.projectRole, nil
}

func (f *fakeModAccess) RequireSystemRole(actor shared.Actor, allowed ...shared.SystemRole) error {
	if !actor.Authenticated {
		return shared.ErrUnauthorized
	}
	for _, r := range allowed {
		if actor.SystemRole == r {
			return nil
		}
	}
	return shared.ErrForbidden
}

type fakeModRepo struct {
	projects      map[int64]domainmod.ProjectTarget
	files         map[int64]domainmod.FileTarget
	snapshots     map[int64]domainmod.SnapshotTarget
	reports       map[int64]domainmod.Report
	userRoles     map[int64]shared.SystemRole
	disabledUsers []int64
	trashedFiles  []int64
	restoredFiles []int64
	nextID        int64
}

func newFakeModRepo() *fakeModRepo {
	return &fakeModRepo{
		projects:  make(map[int64]domainmod.ProjectTarget),
		files:     make(map[int64]domainmod.FileTarget),
		snapshots: make(map[int64]domainmod.SnapshotTarget),
		reports:   make(map[int64]domainmod.Report),
		userRoles: make(map[int64]shared.SystemRole),
		nextID:    1,
	}
}

func (r *fakeModRepo) GetProjectTarget(_ context.Context, projectID int64) (domainmod.ProjectTarget, error) {
	p, ok := r.projects[projectID]
	if !ok {
		return domainmod.ProjectTarget{}, shared.ErrNotFound
	}
	return p, nil
}

func (r *fakeModRepo) GetFileTarget(_ context.Context, fileID int64) (domainmod.FileTarget, error) {
	f, ok := r.files[fileID]
	if !ok {
		return domainmod.FileTarget{}, shared.ErrNotFound
	}
	return f, nil
}

func (r *fakeModRepo) GetSnapshotTarget(_ context.Context, snapshotID int64) (domainmod.SnapshotTarget, error) {
	s, ok := r.snapshots[snapshotID]
	if !ok {
		return domainmod.SnapshotTarget{}, shared.ErrNotFound
	}
	return s, nil
}

func (r *fakeModRepo) CreateAbuseReport(_ context.Context, params domainmod.CreateReportParams) (domainmod.Report, error) {
	id := r.nextID
	r.nextID++
	report := domainmod.Report{
		ID:                id,
		ProjectID:         params.ProjectID,
		FileID:            params.FileID,
		SnapshotID:        params.SnapshotID,
		ReporterID:        params.ReporterID,
		Reason:            params.Reason,
		Status:            domainmod.StatusPending,
		ResolutionActions: []domainmod.Action{},
		CreatedAt:         time.Now().UTC(),
	}
	r.reports[id] = report
	return report, nil
}

func (r *fakeModRepo) GetAbuseReportByID(_ context.Context, id int64) (domainmod.Report, error) {
	rep, ok := r.reports[id]
	if !ok {
		return domainmod.Report{}, shared.ErrNotFound
	}
	return rep, nil
}

func (r *fakeModRepo) ListAbuseReportQueue(_ context.Context, status domainmod.Status, reason *domainmod.Reason, _ shared.Page) ([]domainmod.Report, error) {
	var out []domainmod.Report
	for _, rep := range r.reports {
		if rep.Status != status {
			continue
		}
		if reason != nil && rep.Reason != *reason {
			continue
		}
		out = append(out, rep)
	}
	return out, nil
}

func (r *fakeModRepo) ClaimAbuseReport(_ context.Context, reportID, moderatorID int64) (domainmod.Report, error) {
	rep, ok := r.reports[reportID]
	if !ok || rep.Status != domainmod.StatusPending {
		return domainmod.Report{}, shared.ErrNotFound
	}
	rep.Status = domainmod.StatusReviewing
	rep.ModeratorID = &moderatorID
	r.reports[reportID] = rep
	return rep, nil
}

func (r *fakeModRepo) ResolveAbuseReport(_ context.Context, params domainmod.ResolveReportParams) (domainmod.Report, error) {
	rep, ok := r.reports[params.ReportID]
	if !ok || rep.Status == domainmod.StatusClosed {
		return domainmod.Report{}, shared.ErrNotFound
	}
	now := time.Now().UTC()
	rep.Status = domainmod.StatusClosed
	rep.ModeratorID = &params.ModeratorID
	dec := params.Decision
	rep.Decision = &dec
	rep.ResolutionActions = params.ResolutionActions
	rep.Resolution = params.Resolution
	rep.ResolvedAt = &now
	r.reports[params.ReportID] = rep
	return rep, nil
}

func (r *fakeModRepo) SetProjectPublic(_ context.Context, projectID int64, isPublic bool) error {
	p, ok := r.projects[projectID]
	if !ok {
		return shared.ErrNotFound
	}
	p.IsPublic = isPublic
	r.projects[projectID] = p
	return nil
}

func (r *fakeModRepo) TrashFile(_ context.Context, fileID int64) error {
	f, ok := r.files[fileID]
	if !ok {
		return shared.ErrNotFound
	}
	f.Trashed = true
	r.files[fileID] = f
	r.trashedFiles = append(r.trashedFiles, fileID)
	return nil
}

func (r *fakeModRepo) RestoreFile(_ context.Context, fileID int64) error {
	f, ok := r.files[fileID]
	if !ok {
		return shared.ErrNotFound
	}
	f.Trashed = false
	r.files[fileID] = f
	r.restoredFiles = append(r.restoredFiles, fileID)
	return nil
}

func (r *fakeModRepo) GetUserSystemRole(_ context.Context, userID int64) (shared.SystemRole, error) {
	if role, ok := r.userRoles[userID]; ok {
		return role, nil
	}
	return shared.SystemRoleUser, nil
}

func (r *fakeModRepo) DisableUserAndRevokeSessions(_ context.Context, userID int64) error {
	r.disabledUsers = append(r.disabledUsers, userID)
	return nil
}

func TestCreateAbuseReportGuestAndAuthenticated(t *testing.T) {
	repo := newFakeModRepo()
	repo.projects[1] = domainmod.ProjectTarget{ID: 1, OwnerID: 100, IsPublic: true}
	repo.projects[2] = domainmod.ProjectTarget{ID: 2, OwnerID: 101, IsPublic: false}
	repo.files[10] = domainmod.FileTarget{ID: 10, ProjectID: 1}
	repo.snapshots[50] = domainmod.SnapshotTarget{ID: 50, FileID: 10, ProjectID: 1}

	svc := appmod.NewService(repo, &fakeModTx{}, &fakeModAccess{projectErr: shared.ErrForbidden}, &fakeModRecorder{})

	privID := int64(2)
	if _, err := svc.CreateReport(context.Background(), shared.Actor{}, appmod.CreateReportInput{
		ProjectID: &privID,
		Reason:    domainmod.ReasonSpam,
	}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected forbidden for guest reporting private project, got %v", err)
	}

	snapID := int64(50)
	guestReport, err := svc.CreateReport(context.Background(), shared.Actor{}, appmod.CreateReportInput{
		SnapshotID: &snapID,
		Reason:     domainmod.ReasonIllegal,
	})
	if err != nil {
		t.Fatalf("guest report on public snapshot failed: %v", err)
	}
	if guestReport.ReporterID != nil || guestReport.ProjectID == nil || *guestReport.ProjectID != 1 || guestReport.FileID == nil || *guestReport.FileID != 10 {
		t.Fatalf("unexpected resolved targets on guest report: %+v", guestReport)
	}
}

func TestModerationClaimAndResolveSideEffects(t *testing.T) {
	repo := newFakeModRepo()
	repo.projects[1] = domainmod.ProjectTarget{ID: 1, OwnerID: 77, IsPublic: true}
	repo.files[10] = domainmod.FileTarget{ID: 10, ProjectID: 1}

	tx := &fakeModTx{}
	rec := &fakeModRecorder{}
	svc := appmod.NewService(repo, tx, &fakeModAccess{}, rec)

	reporter := shared.Actor{UserID: 55, SystemRole: shared.SystemRoleUser, Authenticated: true}
	mod1 := shared.Actor{UserID: 2, SystemRole: shared.SystemRoleModerator, Authenticated: true}
	mod2 := shared.Actor{UserID: 3, SystemRole: shared.SystemRoleModerator, Authenticated: true}

	projID := int64(1)
	projReport, err := svc.CreateReport(context.Background(), reporter, appmod.CreateReportInput{
		ProjectID: &projID,
		Reason:    domainmod.ReasonHarassment,
	})
	if err != nil {
		t.Fatalf("create project report failed: %v", err)
	}

	if _, err := svc.ListQueue(context.Background(), reporter, domainmod.StatusPending, nil, shared.Page{}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected forbidden for non-moderator listing queue, got %v", err)
	}
	queue, err := svc.ListQueue(context.Background(), mod1, "", nil, shared.Page{})
	if err != nil || len(queue) != 1 {
		t.Fatalf("expected 1 queued report, got len=%d err=%v", len(queue), err)
	}

	claimed, err := svc.ClaimReport(context.Background(), mod1, projReport.ID)
	if err != nil || claimed.Status != domainmod.StatusReviewing {
		t.Fatalf("claim failed: status=%s err=%v", claimed.Status, err)
	}

	if _, err := svc.ResolveReport(context.Background(), mod2, projReport.ID, appmod.ResolveReportInput{
		Decision: domainmod.DecisionDismissed,
	}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected forbidden for different moderator resolving claimed report, got %v", err)
	}

	if _, err := svc.ResolveReport(context.Background(), mod1, projReport.ID, appmod.ResolveReportInput{
		Decision:          domainmod.DecisionActionTaken,
		ResolutionActions: []domainmod.Action{domainmod.ActionAuthorWarned, domainmod.ActionAuthorBanned},
	}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for warn+ban combo, got %v", err)
	}

	note := "Violation confirmed"
	resolved, err := svc.ResolveReport(context.Background(), mod1, projReport.ID, appmod.ResolveReportInput{
		Decision:          domainmod.DecisionActionTaken,
		ResolutionActions: []domainmod.Action{domainmod.ActionContentRemoved, domainmod.ActionAuthorBanned},
		Resolution:        &note,
	})
	if err != nil {
		t.Fatalf("resolve project report failed: %v", err)
	}
	if resolved.Status != domainmod.StatusClosed {
		t.Fatalf("expected closed status, got %s", resolved.Status)
	}
	if repo.projects[1].IsPublic {
		t.Fatal("expected project to be made private on content_removed")
	}
	if len(repo.disabledUsers) != 1 || repo.disabledUsers[0] != 77 {
		t.Fatalf("expected author 77 to be banned, got %v", repo.disabledUsers)
	}

	repo.projects[1] = domainmod.ProjectTarget{ID: 1, OwnerID: 77, IsPublic: true}
	fileID := int64(10)
	fileReport, err := svc.CreateReport(context.Background(), reporter, appmod.CreateReportInput{
		FileID: &fileID,
		Reason: domainmod.ReasonInappropriate,
	})
	if err != nil {
		t.Fatalf("create file report failed: %v", err)
	}

	_, err = svc.ResolveReport(context.Background(), mod1, fileReport.ID, appmod.ResolveReportInput{
		Decision: domainmod.DecisionActionTaken,
		ResolutionActions: []domainmod.Action{
			domainmod.ActionContentRemoved,
			domainmod.ActionAuthorWarned,
			domainmod.ActionReporterWarned,
		},
	})
	if err != nil {
		t.Fatalf("resolve file report failed: %v", err)
	}
	if len(repo.trashedFiles) != 1 || repo.trashedFiles[0] != 10 {
		t.Fatalf("expected file 10 to be trashed, got %v", repo.trashedFiles)
	}
	if !repo.projects[1].IsPublic {
		t.Fatal("expected file-level content_removed to trash file without hiding entire project")
	}

	foundAuthorWarn := false
	foundReporterWarn := false
	for _, ev := range rec.events {
		if ev.Action == "moderation.author_warned" && len(ev.TargetUserIDs) == 1 && ev.TargetUserIDs[0] == 77 {
			foundAuthorWarn = true
		}
		if ev.Action == "moderation.reporter_warned" && len(ev.TargetUserIDs) == 1 && ev.TargetUserIDs[0] == 55 {
			foundReporterWarn = true
		}
	}
	if !foundAuthorWarn || !foundReporterWarn {
		t.Fatalf("expected both author and reporter warning notifications, got events=%+v", rec.events)
	}
}
