package activity_test

import (
	"context"
	"encoding/json"
	"errors"
	"testing"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	appactivity "github.com/RinatGazizullin/searchive/backend/internal/application/activity"
	domainactivity "github.com/RinatGazizullin/searchive/backend/internal/domain/activity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type fakeActivityRepo struct {
	created       []domainactivity.RecordParams
	syncEvents    []domainactivity.Event
	readAt        time.Time
	unreadCount   int
	fileEvents    []domainactivity.Event
	projectEvents []domainactivity.Event
	globalEvents  []domainactivity.Event
	globalFilter  domainactivity.GlobalFilter
	adminLogins   []domainactivity.AdminLoginAudit
	lastSyncSince time.Time
	lastSyncLimit int32
	lastPage      shared.Page
}

func (f *fakeActivityRepo) Create(_ context.Context, params domainactivity.RecordParams) (domainactivity.Event, error) {
	f.created = append(f.created, params)
	return domainactivity.Event{
		ID:            int64(len(f.created)),
		ProjectID:     params.ProjectID,
		FileID:        params.FileID,
		UserID:        params.UserID,
		TargetUserIDs: params.TargetUserIDs,
		Action:        params.Action,
		Details:       params.Details,
		CreatedAt:     time.Now().UTC(),
	}, nil
}

func (f *fakeActivityRepo) GetUserSyncFeed(_ context.Context, _ int64, since time.Time, limit int32) ([]domainactivity.Event, error) {
	f.lastSyncSince = since
	f.lastSyncLimit = limit
	return f.syncEvents, nil
}

func (f *fakeActivityRepo) GetUserNotificationsReadAt(_ context.Context, _ int64) (time.Time, error) {
	return f.readAt, nil
}

func (f *fakeActivityRepo) CountUnreadTargetedNotifications(_ context.Context, _ int64, _ time.Time) (int, error) {
	return f.unreadCount, nil
}

func (f *fakeActivityRepo) ListFileActivity(_ context.Context, _ int64, page shared.Page) ([]domainactivity.Event, error) {
	f.lastPage = page
	return f.fileEvents, nil
}

func (f *fakeActivityRepo) ListProjectActivity(_ context.Context, _ int64, page shared.Page) ([]domainactivity.Event, error) {
	f.lastPage = page
	return f.projectEvents, nil
}

func (f *fakeActivityRepo) ListGlobalActivity(_ context.Context, filter domainactivity.GlobalFilter) ([]domainactivity.Event, error) {
	f.globalFilter = filter
	return f.globalEvents, nil
}

func (f *fakeActivityRepo) ListAdminLoginAudit(_ context.Context, page shared.Page) ([]domainactivity.AdminLoginAudit, error) {
	f.lastPage = page
	return f.adminLogins, nil
}

type fakeAccessChecker struct {
	projectRole shared.Role
	projectErr  error
	nodeRole    shared.Role
	nodeErr     error
}

func (f *fakeAccessChecker) EffectiveProjectRole(_ context.Context, _ shared.Actor, _ int64) (shared.Role, error) {
	return f.projectRole, f.projectErr
}

func (f *fakeAccessChecker) EffectiveNodeRole(_ context.Context, _ shared.Actor, _ int64) (shared.Role, error) {
	return f.nodeRole, f.nodeErr
}

func (f *fakeAccessChecker) RequireProjectRole(_ context.Context, _ shared.Actor, _ int64, minRole shared.Role) (shared.Role, error) {
	if f.projectErr != nil {
		return "", f.projectErr
	}
	if !f.projectRole.AtLeast(minRole) {
		return "", shared.ErrForbidden
	}
	return f.projectRole, nil
}

func (f *fakeAccessChecker) RequireNodeRole(_ context.Context, _ shared.Actor, _ int64, minRole shared.Role) (shared.Role, error) {
	if f.nodeErr != nil {
		return "", f.nodeErr
	}
	if !f.nodeRole.AtLeast(minRole) {
		return "", shared.ErrForbidden
	}
	return f.nodeRole, nil
}

func (f *fakeAccessChecker) RequireSystemRole(actor shared.Actor, allowed ...shared.SystemRole) error {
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

func TestRecordEventAndDeduplicateTargets(t *testing.T) {
	repo := &fakeActivityRepo{}
	svc := appactivity.NewService(repo, &fakeAccessChecker{})

	if err := svc.Record(context.Background(), application.ActivityEvent{Action: "   "}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error for blank action, got %v", err)
	}

	projectID := int64(10)
	userID := int64(5)
	err := svc.Record(context.Background(), application.ActivityEvent{
		ProjectID:     &projectID,
		UserID:        &userID,
		TargetUserIDs: []int64{2, 3, 2, 0, -1, 3},
		Action:        "invitation.created",
		Details:       json.RawMessage(`{"role":"viewer"}`),
	})
	if err != nil {
		t.Fatalf("unexpected record error: %v", err)
	}
	if len(repo.created) != 1 {
		t.Fatalf("expected 1 created record, got %d", len(repo.created))
	}
	if len(repo.created[0].TargetUserIDs) != 2 || repo.created[0].TargetUserIDs[0] != 2 || repo.created[0].TargetUserIDs[1] != 3 {
		t.Fatalf("expected deduplicated targets [2 3], got %v", repo.created[0].TargetUserIDs)
	}
}

func TestGetSyncFeed(t *testing.T) {
	fixedNow := time.Date(2026, 12, 21, 15, 0, 0, 0, time.UTC)
	since := fixedNow.Add(-5 * time.Minute)
	repo := &fakeActivityRepo{
		syncEvents: []domainactivity.Event{
			{ID: 1, Action: "file.created", TargetUserIDs: []int64{7}, CreatedAt: fixedNow.Add(-time.Minute)},
		},
		readAt:      fixedNow.Add(-10 * time.Minute),
		unreadCount: 3,
	}
	svc := appactivity.NewService(repo, &fakeAccessChecker{}).WithClock(func() time.Time { return fixedNow })

	if _, err := svc.GetSyncFeed(context.Background(), shared.Actor{}, since, 50); !errors.Is(err, shared.ErrUnauthorized) {
		t.Fatalf("expected unauthorized for guest, got %v", err)
	}

	actor := shared.Actor{UserID: 7, SystemRole: shared.SystemRoleUser, Authenticated: true}
	feed, err := svc.GetSyncFeed(context.Background(), actor, since, 500)
	if err != nil {
		t.Fatalf("unexpected sync error: %v", err)
	}
	if len(feed.Events) != 1 || feed.UnreadCount != 3 || !feed.ServerTime.Equal(fixedNow) {
		t.Fatalf("unexpected sync feed: %+v", feed)
	}
	if repo.lastSyncLimit != 200 {
		t.Fatalf("expected clamped limit 200, got %d", repo.lastSyncLimit)
	}
}

func TestListFileAndProjectActivityAccessControl(t *testing.T) {
	repo := &fakeActivityRepo{
		fileEvents:    []domainactivity.Event{{ID: 1, Action: "snapshot.created"}},
		projectEvents: []domainactivity.Event{{ID: 2, Action: "file.created"}},
	}
	deniedAccess := &fakeAccessChecker{nodeErr: shared.ErrForbidden, projectErr: shared.ErrForbidden}
	svcDenied := appactivity.NewService(repo, deniedAccess)

	actor := shared.Actor{UserID: 4, SystemRole: shared.SystemRoleUser, Authenticated: true}
	if _, err := svcDenied.ListFileActivity(context.Background(), actor, 99, shared.Page{}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected forbidden for file activity, got %v", err)
	}
	if _, err := svcDenied.ListProjectActivity(context.Background(), actor, 10, shared.Page{}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected forbidden for project activity, got %v", err)
	}

	allowedAccess := &fakeAccessChecker{nodeRole: shared.RoleViewer, projectRole: shared.RoleViewer}
	svcAllowed := appactivity.NewService(repo, allowedAccess)
	fileEvents, err := svcAllowed.ListFileActivity(context.Background(), actor, 99, shared.Page{Limit: 10})
	if err != nil || len(fileEvents) != 1 {
		t.Fatalf("expected 1 file event, got len=%d err=%v", len(fileEvents), err)
	}
	projEvents, err := svcAllowed.ListProjectActivity(context.Background(), actor, 10, shared.Page{Limit: 10})
	if err != nil || len(projEvents) != 1 {
		t.Fatalf("expected 1 project event, got len=%d err=%v", len(projEvents), err)
	}
}

func TestListGlobalActivityAndAdminLoginAuditAdminOnly(t *testing.T) {
	repo := &fakeActivityRepo{
		globalEvents: []domainactivity.Event{{ID: 1, Action: "admin.login"}},
		adminLogins:  []domainactivity.AdminLoginAudit{{ID: 1, CreatedAt: time.Now().UTC()}},
	}
	svc := appactivity.NewService(repo, &fakeAccessChecker{})

	modActor := shared.Actor{UserID: 2, SystemRole: shared.SystemRoleModerator, Authenticated: true}
	if _, err := svc.ListGlobalActivity(context.Background(), modActor, domainactivity.GlobalFilter{}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected forbidden for moderator global activity, got %v", err)
	}
	if _, err := svc.ListAdminLoginAudit(context.Background(), modActor, shared.Page{}); !errors.Is(err, shared.ErrForbidden) {
		t.Fatalf("expected forbidden for moderator login audit, got %v", err)
	}

	adminActor := shared.Actor{UserID: 1, SystemRole: shared.SystemRoleAdmin, Authenticated: true}
	from := time.Date(2026, 12, 22, 0, 0, 0, 0, time.UTC)
	to := time.Date(2026, 12, 21, 0, 0, 0, 0, time.UTC)
	if _, err := svc.ListGlobalActivity(context.Background(), adminActor, domainactivity.GlobalFilter{FromTime: &from, ToTime: &to}); !errors.Is(err, shared.ErrValidation) {
		t.Fatalf("expected validation error when from_time > to_time, got %v", err)
	}

	events, err := svc.ListGlobalActivity(context.Background(), adminActor, domainactivity.GlobalFilter{Page: shared.Page{Limit: 25}})
	if err != nil || len(events) != 1 {
		t.Fatalf("expected 1 global event, got len=%d err=%v", len(events), err)
	}
	audits, err := svc.ListAdminLoginAudit(context.Background(), adminActor, shared.Page{Limit: 25})
	if err != nil || len(audits) != 1 {
		t.Fatalf("expected 1 admin login audit, got len=%d err=%v", len(audits), err)
	}
}
