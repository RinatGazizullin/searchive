package activity

import (
	"context"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type Repository interface {
	Create(ctx context.Context, params RecordParams) (Event, error)
	GetUserSyncFeed(ctx context.Context, userID int64, since time.Time, limit int32) ([]Event, error)
	GetUserNotificationsReadAt(ctx context.Context, userID int64) (time.Time, error)
	CountUnreadTargetedNotifications(ctx context.Context, userID int64, since time.Time) (int, error)
	ListFileActivity(ctx context.Context, fileID int64, page shared.Page) ([]Event, error)
	ListProjectActivity(ctx context.Context, projectID int64, page shared.Page) ([]Event, error)
	ListGlobalActivity(ctx context.Context, filter GlobalFilter) ([]Event, error)
	ListAdminLoginAudit(ctx context.Context, page shared.Page) ([]AdminLoginAudit, error)
}
