package activity

import (
	"context"
	"encoding/json"
	"strings"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/application"
	domainactivity "github.com/RinatGazizullin/searchive/backend/internal/domain/activity"
	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

const (
	defaultPageLimit int32 = 50
	maxPageLimit     int32 = 200
)

type Service struct {
	repo   domainactivity.Repository
	access application.AccessChecker
	hub    RealtimePublisher
	now    func() time.Time
}

var _ application.ActivityRecorder = (*Service)(nil)

func NewService(repo domainactivity.Repository, access application.AccessChecker) *Service {
	return &Service{
		repo:   repo,
		access: access,
		now:    time.Now,
	}
}

func (s *Service) WithClock(now func() time.Time) *Service {
	if now != nil {
		s.now = now
	}
	return s
}

func (s *Service) WithHub(hub RealtimePublisher) *Service {
	s.hub = hub
	return s
}

func (s *Service) Record(ctx context.Context, event application.ActivityEvent) error {
	action := strings.TrimSpace(event.Action)
	if action == "" {
		return &shared.ValidationError{Field: "action", Message: "action is required"}
	}

	targets := normalizeUserIDs(event.TargetUserIDs)
	var details json.RawMessage
	if len(event.Details) > 0 {
		details = event.Details
	}

	_, err := s.repo.Create(ctx, domainactivity.RecordParams{
		ProjectID:     event.ProjectID,
		FileID:        event.FileID,
		UserID:        event.UserID,
		TargetUserIDs: targets,
		Action:        action,
		Details:       details,
	})
	if err == nil && s.hub != nil {
		s.hub.Publish(RealtimeEvent{
			Type:          "event",
			Action:        action,
			ProjectID:     event.ProjectID,
			FileID:        event.FileID,
			UserID:        event.UserID,
			TargetUserIDs: targets,
			Timestamp:     s.now().UTC(),
		})
	}
	return err
}

func (s *Service) GetSyncFeed(ctx context.Context, actor shared.Actor, since time.Time, limit int32) (domainactivity.SyncFeed, error) {
	if !actor.Authenticated {
		return domainactivity.SyncFeed{}, shared.ErrUnauthorized
	}

	page := (shared.Page{Limit: limit}).Normalize(defaultPageLimit, maxPageLimit)
	serverTime := s.now().UTC()

	events, err := s.repo.GetUserSyncFeed(ctx, actor.UserID, since, page.Limit)
	if err != nil {
		return domainactivity.SyncFeed{}, err
	}
	if events == nil {
		events = []domainactivity.Event{}
	}

	readAt, err := s.repo.GetUserNotificationsReadAt(ctx, actor.UserID)
	if err != nil {
		return domainactivity.SyncFeed{}, err
	}

	unreadCount, err := s.repo.CountUnreadTargetedNotifications(ctx, actor.UserID, readAt)
	if err != nil {
		return domainactivity.SyncFeed{}, err
	}

	return domainactivity.SyncFeed{
		Events:      events,
		UnreadCount: unreadCount,
		ServerTime:  serverTime,
	}, nil
}

func (s *Service) ListFileActivity(ctx context.Context, actor shared.Actor, fileID int64, page shared.Page) ([]domainactivity.Event, error) {
	if fileID <= 0 {
		return nil, &shared.ValidationError{Field: "file_id", Message: "must be a positive integer"}
	}
	if _, err := s.access.RequireNodeRole(ctx, actor, fileID, shared.RoleViewer); err != nil {
		return nil, err
	}
	normalized := page.Normalize(defaultPageLimit, maxPageLimit)
	events, err := s.repo.ListFileActivity(ctx, fileID, normalized)
	if err != nil {
		return nil, err
	}
	if events == nil {
		return []domainactivity.Event{}, nil
	}
	return events, nil
}

func (s *Service) ListProjectActivity(ctx context.Context, actor shared.Actor, projectID int64, page shared.Page) ([]domainactivity.Event, error) {
	if projectID <= 0 {
		return nil, &shared.ValidationError{Field: "project_id", Message: "must be a positive integer"}
	}
	if _, err := s.access.RequireProjectRole(ctx, actor, projectID, shared.RoleViewer); err != nil {
		return nil, err
	}
	normalized := page.Normalize(defaultPageLimit, maxPageLimit)
	events, err := s.repo.ListProjectActivity(ctx, projectID, normalized)
	if err != nil {
		return nil, err
	}
	if events == nil {
		return []domainactivity.Event{}, nil
	}
	return events, nil
}

func (s *Service) ListGlobalActivity(ctx context.Context, actor shared.Actor, filter domainactivity.GlobalFilter) ([]domainactivity.Event, error) {
	if err := s.access.RequireSystemRole(actor, shared.SystemRoleAdmin); err != nil {
		return nil, err
	}
	if filter.Action != nil {
		trimmed := strings.TrimSpace(*filter.Action)
		if trimmed == "" {
			filter.Action = nil
		} else {
			filter.Action = &trimmed
		}
	}
	if filter.FromTime != nil && filter.ToTime != nil && filter.FromTime.After(*filter.ToTime) {
		return nil, &shared.ValidationError{Field: "from_time", Message: "from_time must not be after to_time"}
	}
	filter.Page = filter.Page.Normalize(defaultPageLimit, maxPageLimit)

	events, err := s.repo.ListGlobalActivity(ctx, filter)
	if err != nil {
		return nil, err
	}
	if events == nil {
		return []domainactivity.Event{}, nil
	}
	return events, nil
}

func (s *Service) ListAdminLoginAudit(ctx context.Context, actor shared.Actor, page shared.Page) ([]domainactivity.AdminLoginAudit, error) {
	if err := s.access.RequireSystemRole(actor, shared.SystemRoleAdmin); err != nil {
		return nil, err
	}
	normalized := page.Normalize(defaultPageLimit, maxPageLimit)
	entries, err := s.repo.ListAdminLoginAudit(ctx, normalized)
	if err != nil {
		return nil, err
	}
	if entries == nil {
		return []domainactivity.AdminLoginAudit{}, nil
	}
	return entries, nil
}

func normalizeUserIDs(ids []int64) []int64 {
	if len(ids) == 0 {
		return []int64{}
	}
	seen := make(map[int64]struct{}, len(ids))
	result := make([]int64, 0, len(ids))
	for _, id := range ids {
		if id <= 0 {
			continue
		}
		if _, ok := seen[id]; ok {
			continue
		}
		seen[id] = struct{}{}
		result = append(result, id)
	}
	return result
}
