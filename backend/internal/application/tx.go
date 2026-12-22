package application

import (
	"context"
	"encoding/json"
	"time"

	"github.com/RinatGazizullin/searchive/backend/internal/domain/shared"
)

type TxManager interface {
	WithinTransaction(ctx context.Context, fn func(ctx context.Context) error) error
}

type AccessChecker interface {
	EffectiveProjectRole(ctx context.Context, actor shared.Actor, projectID int64) (shared.Role, error)
	EffectiveNodeRole(ctx context.Context, actor shared.Actor, nodeID int64) (shared.Role, error)
	RequireProjectRole(ctx context.Context, actor shared.Actor, projectID int64, minRole shared.Role) (shared.Role, error)
	RequireNodeRole(ctx context.Context, actor shared.Actor, nodeID int64, minRole shared.Role) (shared.Role, error)
	RequireSystemRole(actor shared.Actor, allowed ...shared.SystemRole) error
}

type QuotaSummary struct {
	TotalCapacity  int64
	UsedBytes      int64
	ReservedBytes  int64
	AvailableBytes int64
}

type QuotaReader interface {
	GetUserQuotaSummary(ctx context.Context, userID int64) (QuotaSummary, error)
	LockUserForQuota(ctx context.Context, userID int64) error
}

type ActivityEvent struct {
	ProjectID     *int64
	FileID        *int64
	UserID        *int64
	TargetUserIDs []int64
	Action        string
	Details       json.RawMessage
}

type ActivityRecorder interface {
	Record(ctx context.Context, event ActivityEvent) error
}

type JobNotifier interface {
	Notify()
	Subscribe() (<-chan struct{}, func())
}

type PresignedURL struct {
	URL       string
	ExpiresAt time.Time
}

type ObjectSigner interface {
	PresignUpload(ctx context.Context, objectKey string, contentLength int64, ttl time.Duration) (PresignedURL, error)
	PresignDownload(ctx context.Context, objectKey string, ttl time.Duration) (PresignedURL, error)
	PresignDelete(ctx context.Context, objectKey string, ttl time.Duration) (PresignedURL, error)
}

type ObjectCopier interface {
	CopyObject(ctx context.Context, srcKey, dstKey string) error
}
